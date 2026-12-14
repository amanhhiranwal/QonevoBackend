package services

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"

	"qonevo-backend/internal/config"
	"qonevo-backend/internal/models"
)

// fakeSMTP is a minimal SMTP server that records the DATA payload.
func fakeSMTP(t *testing.T) (port string, got chan string) {

	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		t.Fatal(err)
	}

	got = make(chan string, 1)

	go func() {
		defer ln.Close()

		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		rd := bufio.NewReader(conn)
		write := func(s string) { conn.Write([]byte(s + "\r\n")) }

		write("220 fake ESMTP")

		var data strings.Builder
		inData := false

		for {
			line, err := rd.ReadString('\n')
			if err != nil {
				return
			}

			if inData {
				if line == ".\r\n" {
					inData = false
					got <- data.String()
					write("250 queued")
					continue
				}
				data.WriteString(line)
				continue
			}

			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				write("250 fake")
			case strings.HasPrefix(cmd, "MAIL"), strings.HasPrefix(cmd, "RCPT"):
				write("250 ok")
			case cmd == "DATA":
				write("354 go")
				inData = true
			case cmd == "QUIT":
				write("221 bye")
				return
			default:
				write("250 ok")
			}
		}
	}()

	_, port, _ = net.SplitHostPort(ln.Addr().String())

	return port, got
}

func TestEmailServiceDisabledWithoutConfig(t *testing.T) {

	s := NewEmailService(&config.Config{})

	if s.Enabled() {
		t.Fatal("expected disabled")
	}

	if err := s.SendContactNotification(&models.Contact{}); err != nil {
		t.Fatalf("disabled send should be a no-op, got %v", err)
	}
}

func TestSendContactNotificationIncludesCity(t *testing.T) {

	port, got := fakeSMTP(t)

	s := NewEmailService(&config.Config{
		SMTPHost:        "127.0.0.1",
		SMTPPort:        port,
		SMTPFrom:        "noreply@qonevo.in",
		ContactNotifyTo: "business@qonevo.in, sales@qonevo.in",
	})

	err := s.SendContactNotification(&models.Contact{
		FullName:    "Jane\r\nBcc: evil@x.com",
		Email:       "jane@example.com",
		PhoneNumber: "+919876543210",
		City:        "Jaipur",
		HelpMessage: "Need 2 IFP panels",
	})

	if err != nil {
		t.Fatal(err)
	}

	select {
	case body := <-got:
		for _, want := range []string{"City:    Jaipur", "Reply-To: jane@example.com", "+919876543210", "Need 2 IFP panels"} {
			if !strings.Contains(body, want) {
				t.Errorf("email missing %q:\n%s", want, body)
			}
		}
		if strings.Contains(body, "\r\nBcc:") {
			t.Errorf("header injection not prevented:\n%s", body)
		}
		if strings.Contains(body, "Website") {
			t.Errorf("website should not appear when empty:\n%s", body)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no email received")
	}
}

func TestSendContactNotificationSMTPDown(t *testing.T) {

	s := NewEmailService(&config.Config{
		SMTPHost: "127.0.0.1", SMTPPort: "1", SMTPFrom: "a@b.com", ContactNotifyTo: "c@d.com",
	})

	if err := s.SendContactNotification(&models.Contact{}); err == nil {
		t.Fatal("expected error when SMTP is unreachable")
	}
}
