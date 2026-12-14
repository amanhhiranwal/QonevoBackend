package services

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"qonevo-backend/internal/config"
	"qonevo-backend/internal/models"
)

// EmailService sends notification emails over SMTP.
// It is disabled (Enabled() == false) unless SMTP_HOST, SMTP_FROM and
// CONTACT_NOTIFY_TO are configured, so local/dev setups work without it.
type EmailService struct {
	host     string
	port     string
	username string
	password string
	from     string
	to       []string
	timeout  time.Duration
}

func NewEmailService(cfg *config.Config) *EmailService {

	var to []string

	for _, addr := range strings.Split(cfg.ContactNotifyTo, ",") {
		if addr = strings.TrimSpace(addr); addr != "" {
			to = append(to, addr)
		}
	}

	return &EmailService{
		host:     cfg.SMTPHost,
		port:     cfg.SMTPPort,
		username: cfg.SMTPUsername,
		password: cfg.SMTPPassword,
		from:     cfg.SMTPFrom,
		to:       to,
		timeout:  15 * time.Second,
	}
}

func (s *EmailService) Enabled() bool {
	return s != nil && s.host != "" && s.from != "" && len(s.to) > 0
}

// headerSafe strips CR/LF so user input can never inject mail headers.
func headerSafe(v string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(strings.TrimSpace(v))
}

func orDash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}

	return v
}

// BuildContactEmail renders the notification email for a contact inquiry.
func (s *EmailService) BuildContactEmail(c *models.Contact) []byte {

	var b strings.Builder

	fmt.Fprintf(&b, "From: %s\r\n", headerSafe(s.from))
	fmt.Fprintf(&b, "To: %s\r\n", strings.Join(s.to, ", "))
	fmt.Fprintf(&b, "Reply-To: %s\r\n", headerSafe(c.Email))
	fmt.Fprintf(&b, "Subject: New website inquiry from %s\r\n", headerSafe(c.FullName))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "A new inquiry was submitted on the Qonevo website.\r\n\r\n")
	fmt.Fprintf(&b, "Name:    %s\r\n", headerSafe(c.FullName))
	fmt.Fprintf(&b, "Email:   %s\r\n", headerSafe(c.Email))
	fmt.Fprintf(&b, "Phone:   %s\r\n", headerSafe(c.PhoneNumber))
	fmt.Fprintf(&b, "Company: %s\r\n", orDash(headerSafe(c.CompanyName)))
	fmt.Fprintf(&b, "City:    %s\r\n", orDash(headerSafe(c.City)))

	// Legacy field: only shown when a (older) client still supplies it.
	if c.WebsiteURL != "" {
		fmt.Fprintf(&b, "Website: %s\r\n", headerSafe(c.WebsiteURL))
	}

	fmt.Fprintf(&b, "\r\nMessage:\r\n%s\r\n", strings.ReplaceAll(c.HelpMessage, "\n", "\r\n"))

	return []byte(b.String())
}

// SendContactNotification emails the inquiry to the configured recipients.
func (s *EmailService) SendContactNotification(c *models.Contact) error {

	if !s.Enabled() {
		return nil
	}

	return s.send(s.BuildContactEmail(c))
}

func (s *EmailService) send(msg []byte) error {

	port := s.port

	if port == "" {
		port = "587"
	}

	addr := net.JoinHostPort(s.host, port)

	conn, err := net.DialTimeout("tcp", addr, s.timeout)

	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}

	_ = conn.SetDeadline(time.Now().Add(s.timeout))

	tlsCfg := &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}

	// Port 465 uses implicit TLS; other ports use STARTTLS when offered.
	if port == "465" {
		conn = tls.Client(conn, tlsCfg)
	}

	client, err := smtp.NewClient(conn, s.host)

	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp handshake: %w", err)
	}

	defer client.Close()

	if port != "465" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsCfg); err != nil {
				return fmt.Errorf("smtp starttls: %w", err)
			}
		}
	}

	if s.username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}

	for _, rcpt := range s.to {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp rcpt: %w", err)
		}
	}

	w, err := client.Data()

	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp close data: %w", err)
	}

	return client.Quit()
}
