package service

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"phonebook/models"
	"phonebook/repository"
)

const maxNameLength = 100

var (
	ErrNameRequired   = errors.New("name is required")
	ErrNameTooLong    = errors.New("name must be at most 100 characters")
	ErrPhoneRequired  = errors.New("phone is required")
	ErrPhoneInvalid   = errors.New("phone must contain 10 to 15 digits")
	ErrEmailInvalid   = errors.New("email is invalid")
	ErrDuplicatePhone = errors.New("phone number already exists")
	ErrNoUpdateFields = errors.New("at least one field must be provided")
)

type PhonebookService interface {
	AddContact(name, phone, email string) error
	UpdateContact(id, name, phone, email string) error
	DeleteContact(id string) error
	SearchContacts(query string) []models.Contact
	ListAll() []models.Contact
}

type Service struct {
	repository repository.ContactRepository
}

func NewPhonebookService(repository repository.ContactRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) AddContact(name, phone, email string) error {
	input, err := sanitizeContactInput(name, phone, email)
	if err != nil {
		return fmt.Errorf("service.AddContact: %w", err)
	}
	// Phone number is the unique business key for contacts.
	if s.phoneExists(input.phone, "") {
		return fmt.Errorf("service.AddContact: %w", ErrDuplicatePhone)
	}

	contact, err := models.NewContact(input.name, input.phone, input.email)
	if err != nil {
		return fmt.Errorf("service.AddContact: create contact: %w", err)
	}
	if err := s.repository.Add(contact); err != nil {
		return fmt.Errorf("service.AddContact: save contact: %w", err)
	}

	return nil
}

func (s *Service) UpdateContact(id, name, phone, email string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("service.UpdateContact: id is required")
	}
	if strings.TrimSpace(name) == "" && strings.TrimSpace(phone) == "" && strings.TrimSpace(email) == "" {
		return fmt.Errorf("service.UpdateContact: %w", ErrNoUpdateFields)
	}

	existing, err := s.repository.FindByID(id)
	if err != nil {
		return fmt.Errorf("service.UpdateContact: find contact %q: %w", id, err)
	}

	updated := *existing
	if strings.TrimSpace(name) != "" {
		updated.Name, err = sanitizeName(name)
		if err != nil {
			return fmt.Errorf("service.UpdateContact: %w", err)
		}
	}
	if strings.TrimSpace(phone) != "" {
		updated.Phone, err = sanitizePhone(phone)
		if err != nil {
			return fmt.Errorf("service.UpdateContact: %w", err)
		}
	}
	if strings.TrimSpace(email) != "" {
		updated.Email, err = sanitizeEmail(email)
		if err != nil {
			return fmt.Errorf("service.UpdateContact: %w", err)
		}
	}
	if updated.Phone != existing.Phone && s.phoneExists(updated.Phone, id) {
		return fmt.Errorf("service.UpdateContact: %w", ErrDuplicatePhone)
	}

	if err := s.repository.Update(updated); err != nil {
		return fmt.Errorf("service.UpdateContact: save contact %q: %w", id, err)
	}

	return nil
}

func (s *Service) DeleteContact(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("service.DeleteContact: id is required")
	}
	if err := s.repository.Delete(id); err != nil {
		return fmt.Errorf("service.DeleteContact: delete contact %q: %w", id, err)
	}

	return nil
}

func (s *Service) SearchContacts(query string) []models.Contact {
	contacts := s.repository.FindAll()
	// Names use case-insensitive text matching; phones use digit matching.
	nameQuery := strings.ToLower(strings.TrimSpace(query))
	phoneQuery := digitsOnly(query)
	if nameQuery == "" && phoneQuery == "" {
		return contacts
	}

	results := make([]models.Contact, 0)
	for _, contact := range contacts {
		if nameQuery != "" && strings.Contains(strings.ToLower(contact.Name), nameQuery) {
			results = append(results, contact)
			continue
		}
		if phoneQuery != "" && strings.Contains(contact.Phone, phoneQuery) {
			results = append(results, contact)
		}
	}

	return results
}

func (s *Service) ListAll() []models.Contact {
	return s.repository.FindAll()
}

func (s *Service) phoneExists(phone string, ignoredID string) bool {
	for _, contact := range s.repository.FindAll() {
		if contact.ID != ignoredID && contact.Phone == phone {
			return true
		}
	}

	return false
}

type contactInput struct {
	name  string
	phone string
	email string
}

func sanitizeContactInput(name, phone, email string) (contactInput, error) {
	sanitizedName, err := sanitizeName(name)
	if err != nil {
		return contactInput{}, err
	}

	sanitizedPhone, err := sanitizePhone(phone)
	if err != nil {
		return contactInput{}, err
	}

	sanitizedEmail, err := sanitizeEmail(email)
	if err != nil {
		return contactInput{}, err
	}

	return contactInput{
		name:  sanitizedName,
		phone: sanitizedPhone,
		email: sanitizedEmail,
	}, nil
}

func sanitizeName(name string) (string, error) {
	normalized := strings.Join(strings.Fields(name), " ")
	if normalized == "" {
		return "", ErrNameRequired
	}
	if utf8.RuneCountInString(normalized) > maxNameLength {
		return "", ErrNameTooLong
	}

	return normalized, nil
}

func sanitizePhone(phone string) (string, error) {
	trimmed := strings.TrimSpace(phone)
	if trimmed == "" {
		return "", ErrPhoneRequired
	}

	// Store phones as digits only while accepting common user formatting.
	var builder strings.Builder
	for index, char := range trimmed {
		switch {
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '+' && index == 0:
			continue
		case char == ' ' || char == '-' || char == '(' || char == ')' || char == '.':
			continue
		default:
			return "", ErrPhoneInvalid
		}
	}

	normalized := builder.String()
	if len(normalized) < 10 || len(normalized) > 15 {
		return "", ErrPhoneInvalid
	}

	return normalized, nil
}

func sanitizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" {
		return "", nil
	}

	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized {
		return "", ErrEmailInvalid
	}

	return normalized, nil
}

func digitsOnly(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if unicode.IsDigit(char) {
			builder.WriteRune(char)
		}
	}

	return builder.String()
}
