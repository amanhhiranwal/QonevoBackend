package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"qonevo-backend/internal/models"
	"qonevo-backend/internal/services"
	"qonevo-backend/internal/utils"
)

type ContactController struct {
	service *services.ContactService
}

func NewContactController(
	service *services.ContactService,
) *ContactController {

	return &ContactController{
		service: service,
	}
}

type CreateContactRequest struct {
	FullName string `json:"fullName"`

	Email string `json:"email"`

	CountryCode string `json:"countryCode"`

	PhoneNumber string `json:"phoneNumber"`

	CompanyName string `json:"companyName"`

	City string `json:"city"`

	// Deprecated: replaced by City. Still accepted (optional) so existing
	// integrations that send it keep working; normalized before storing.
	WebsiteURL string `json:"websiteUrl"`

	HelpMessage string `json:"helpMessage"`
}

const maxContactBodyBytes = 64 << 10

var (
	emailRegex       = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	countryCodeRegex = regexp.MustCompile(`^\+[1-9]\d{0,3}$`)
	phoneRegex       = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)
	indiaMobileRegex = regexp.MustCompile(`^\+91[6-9]\d{9}$`)
	cityRegex        = regexp.MustCompile(`^[\p{L}\p{M}][\p{L}\p{M} .,'()\-]*$`)
	phoneSeparators  = strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "")
	multiSpaceRegex  = regexp.MustCompile(`\s+`)
)

// =====================================
// CREATE CONTACT API
// =====================================

func (c *ContactController) CreateContact(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {

		utils.JSON(w, http.StatusMethodNotAllowed, "method not allowed", nil, nil)

		return
	}

	var req CreateContactRequest

	r.Body = http.MaxBytesReader(w, r.Body, maxContactBodyBytes)

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		utils.JSON(w, http.StatusBadRequest, "invalid request body", nil, nil)

		return
	}

	contact, field, msg := validateContactRequest(&req)

	if msg != "" {

		utils.JSON(w, http.StatusBadRequest, msg, nil, map[string]string{field: msg})

		return
	}

	// =====================================
	// SAVE
	// =====================================

	if err := c.service.CreateContact(contact); err != nil {

		// Log the cause only; never the submitted personal data.
		log.Printf("failed to create contact: %v", err)

		utils.JSON(
			w,
			http.StatusInternalServerError,
			"we could not process your request right now, please try again later",
			nil,
			nil,
		)

		return
	}

	utils.JSON(
		w,
		http.StatusCreated,
		"contact created successfully",
		nil,
		nil,
	)
}

// validateContactRequest sanitizes and validates the payload.
// On failure it returns the offending field name and a user-facing message.
func validateContactRequest(
	req *CreateContactRequest,
) (contact *models.Contact, field string, msg string) {

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.CountryCode = strings.TrimSpace(req.CountryCode)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.CompanyName = strings.TrimSpace(req.CompanyName)
	req.City = multiSpaceRegex.ReplaceAllString(strings.TrimSpace(req.City), " ")
	req.HelpMessage = strings.TrimSpace(req.HelpMessage)

	// =====================================
	// NAME / EMAIL
	// =====================================

	if req.FullName == "" {
		return nil, "fullName", "full name is required"
	}

	if utf8.RuneCountInString(req.FullName) > 255 {
		return nil, "fullName", "full name is too long"
	}

	if req.Email == "" {
		return nil, "email", "email is required"
	}

	if len(req.Email) > 255 || !emailRegex.MatchString(req.Email) {
		return nil, "email", "invalid email"
	}

	// =====================================
	// PHONE
	// =====================================

	if req.PhoneNumber == "" {
		return nil, "phoneNumber", "phone number is required"
	}

	number := phoneSeparators.Replace(req.PhoneNumber)

	var fullPhone string

	switch {

	case strings.HasPrefix(number, "+"):
		fullPhone = number

	case req.CountryCode == "":
		return nil, "countryCode", "country code is required"

	default:

		if !strings.HasPrefix(req.CountryCode, "+") {
			req.CountryCode = "+" + req.CountryCode
		}

		if !countryCodeRegex.MatchString(req.CountryCode) {
			return nil, "countryCode", "invalid country code"
		}

		fullPhone = req.CountryCode + number
	}

	if !phoneRegex.MatchString(fullPhone) {
		return nil, "phoneNumber", "invalid phone number"
	}

	if strings.HasPrefix(fullPhone, "+91") && !indiaMobileRegex.MatchString(fullPhone) {
		return nil, "phoneNumber", "invalid phone number: Indian numbers must be 10 digits"
	}

	// =====================================
	// COMPANY / CITY / WEBSITE
	// =====================================

	if utf8.RuneCountInString(req.CompanyName) > 255 {
		return nil, "companyName", "company name is too long"
	}

	if req.City == "" {
		return nil, "city", "city is required"
	}

	if n := utf8.RuneCountInString(req.City); n < 2 || n > 100 || !cityRegex.MatchString(req.City) {
		return nil, "city", "invalid city"
	}

	website, err := utils.NormalizeWebsiteURL(req.WebsiteURL)

	if err != nil {
		return nil, "websiteUrl", "invalid website url"
	}

	// =====================================
	// MESSAGE
	// =====================================

	if req.HelpMessage == "" {
		return nil, "helpMessage", "message is required"
	}

	if utf8.RuneCountInString(req.HelpMessage) > 5000 {
		return nil, "helpMessage", "message is too long"
	}

	return &models.Contact{
		FullName:    req.FullName,
		Email:       req.Email,
		PhoneNumber: fullPhone,
		CompanyName: req.CompanyName,
		City:        req.City,
		WebsiteURL:  website,
		HelpMessage: req.HelpMessage,
	}, "", ""
}
