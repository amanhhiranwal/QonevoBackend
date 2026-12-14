package services

import (
	"log"

	"qonevo-backend/internal/models"
	"qonevo-backend/internal/repositories"
)

type ContactService struct {
	repo  *repositories.ContactRepository
	email *EmailService
}

func NewContactService(
	repo *repositories.ContactRepository,
	email *EmailService,
) *ContactService {

	return &ContactService{
		repo:  repo,
		email: email,
	}
}

// =====================================
// CREATE CONTACT
// =====================================

// CreateContact stores the inquiry, then notifies the team by email.
// The inquiry is the source of truth: an email failure is logged but never
// fails the submission, and never blocks the HTTP response.
func (s *ContactService) CreateContact(
	contact *models.Contact,
) error {

	if err := s.repo.CreateContact(contact); err != nil {
		return err
	}

	if s.email.Enabled() {

		saved := *contact

		go func() {

			if err := s.email.SendContactNotification(&saved); err != nil {
				log.Printf("contact notification email failed: %v", err)
			}
		}()
	}

	return nil
}
