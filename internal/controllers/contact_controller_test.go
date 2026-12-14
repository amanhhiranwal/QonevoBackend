package controllers

import "testing"

func validReq() CreateContactRequest {
	return CreateContactRequest{
		FullName:    "Jane Doe",
		Email:       "Jane@Example.com",
		CountryCode: "+91",
		PhoneNumber: "9876543210",
		CompanyName: "Acme",
		City:        "  New   Delhi ",
		HelpMessage: "Hello",
	}
}

func TestValidateContactRequest(t *testing.T) {

	tests := []struct {
		name      string
		mutate    func(r *CreateContactRequest)
		wantField string
	}{
		{"valid", func(r *CreateContactRequest) {}, ""},
		{"missing name", func(r *CreateContactRequest) { r.FullName = " " }, "fullName"},
		{"missing email", func(r *CreateContactRequest) { r.Email = "" }, "email"},
		{"bad email", func(r *CreateContactRequest) { r.Email = "foo@bar" }, "email"},
		{"missing phone", func(r *CreateContactRequest) { r.PhoneNumber = "" }, "phoneNumber"},
		{"missing country code", func(r *CreateContactRequest) { r.CountryCode = "" }, "countryCode"},
		{"country code without plus", func(r *CreateContactRequest) { r.CountryCode = "91" }, ""},
		{"bad country code", func(r *CreateContactRequest) { r.CountryCode = "+0" }, "countryCode"},
		{"short india phone", func(r *CreateContactRequest) { r.PhoneNumber = "98765" }, "phoneNumber"},
		{"india phone starts with 1", func(r *CreateContactRequest) { r.PhoneNumber = "1234567890" }, "phoneNumber"},
		{"letters in phone", func(r *CreateContactRequest) { r.PhoneNumber = "98765abcde" }, "phoneNumber"},
		{"intl phone in number field", func(r *CreateContactRequest) { r.CountryCode = ""; r.PhoneNumber = "+971 50 123 4567" }, ""},
		{"uae 9 digits", func(r *CreateContactRequest) { r.CountryCode = "+971"; r.PhoneNumber = "501234567" }, ""},
		{"missing city", func(r *CreateContactRequest) { r.City = "" }, "city"},
		{"one-char city", func(r *CreateContactRequest) { r.City = "A" }, "city"},
		{"numeric city", func(r *CreateContactRequest) { r.City = "12345" }, "city"},
		{"unicode city", func(r *CreateContactRequest) { r.City = "Zürich" }, ""},
		{"city with apostrophe", func(r *CreateContactRequest) { r.City = "Coeur d'Alene" }, ""},
		{"missing message", func(r *CreateContactRequest) { r.HelpMessage = "" }, "helpMessage"},
		{"legacy website without protocol", func(r *CreateContactRequest) { r.WebsiteURL = "example.com" }, ""},
		{"bad legacy website", func(r *CreateContactRequest) { r.WebsiteURL = "not a url" }, "websiteUrl"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validReq()
			tt.mutate(&req)

			contact, field, msg := validateContactRequest(&req)

			if field != tt.wantField {
				t.Fatalf("field = %q (%s); want %q", field, msg, tt.wantField)
			}

			if tt.wantField == "" && contact == nil {
				t.Fatal("expected contact, got nil")
			}
		})
	}
}

func TestValidateContactRequestNormalizes(t *testing.T) {

	req := validReq()
	req.WebsiteURL = "www.example.com"

	c, field, msg := validateContactRequest(&req)

	if field != "" {
		t.Fatalf("unexpected error %s: %s", field, msg)
	}

	if c.City != "New Delhi" || c.Email != "jane@example.com" ||
		c.PhoneNumber != "+919876543210" || c.WebsiteURL != "https://www.example.com" {
		t.Fatalf("not normalized: %+v", c)
	}
}
