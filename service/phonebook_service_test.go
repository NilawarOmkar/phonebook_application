package service

import (
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"phonebook/models"
	"phonebook/repository"
)

type fakeRepository struct {
	contacts map[string]models.Contact
}

func newFakeRepository(contacts ...models.Contact) *fakeRepository {
	repo := &fakeRepository{contacts: make(map[string]models.Contact, len(contacts))}
	for _, contact := range contacts {
		repo.contacts[contact.ID] = contact
	}

	return repo
}

func (f *fakeRepository) Add(contact models.Contact) error {
	f.contacts[contact.ID] = contact
	return nil
}

func (f *fakeRepository) Update(contact models.Contact) error {
	if _, exists := f.contacts[contact.ID]; !exists {
		return repository.ErrContactNotFound
	}

	f.contacts[contact.ID] = contact
	return nil
}

func (f *fakeRepository) Delete(id string) error {
	if _, exists := f.contacts[id]; !exists {
		return repository.ErrContactNotFound
	}

	delete(f.contacts, id)
	return nil
}

func (f *fakeRepository) FindByID(id string) (*models.Contact, error) {
	contact, exists := f.contacts[id]
	if !exists {
		return nil, repository.ErrContactNotFound
	}

	return &contact, nil
}

func (f *fakeRepository) FindAll() []models.Contact {
	contacts := make([]models.Contact, 0, len(f.contacts))
	for _, contact := range f.contacts {
		contacts = append(contacts, contact)
	}
	sort.SliceStable(contacts, func(i, j int) bool {
		return strings.ToLower(contacts[i].Name) < strings.ToLower(contacts[j].Name)
	})

	return contacts
}

func TestAddContactSanitizesInputAndRejectsDuplicatePhone(t *testing.T) {
	repo := newFakeRepository()
	service := NewPhonebookService(repo)

	err := service.AddContact("  Ada   Lovelace  ", "+1 (555) 123-4567", "ADA@EXAMPLE.COM")
	if err != nil {
		t.Fatalf("add contact: %v", err)
	}

	contacts := repo.FindAll()
	if len(contacts) != 1 {
		t.Fatalf("expected one contact, got %#v", contacts)
	}
	if contacts[0].Name != "Ada Lovelace" {
		t.Fatalf("expected normalized name, got %q", contacts[0].Name)
	}
	if contacts[0].Phone != "15551234567" {
		t.Fatalf("expected normalized phone, got %q", contacts[0].Phone)
	}
	if contacts[0].Email != "ada@example.com" {
		t.Fatalf("expected normalized email, got %q", contacts[0].Email)
	}

	err = service.AddContact("Other", "15551234567", "other@example.com")
	if !errors.Is(err, ErrDuplicatePhone) {
		t.Fatalf("expected duplicate phone error, got %v", err)
	}
}

func TestUpdateContactRejectsDuplicatePhone(t *testing.T) {
	now := time.Now().UTC()
	repo := newFakeRepository(
		models.Contact{ID: "ada", Name: "Ada", Phone: "1111111111", CreatedAt: now},
		models.Contact{ID: "grace", Name: "Grace", Phone: "2222222222", CreatedAt: now},
	)
	service := NewPhonebookService(repo)

	err := service.UpdateContact("ada", "", "2222222222", "")
	if !errors.Is(err, ErrDuplicatePhone) {
		t.Fatalf("expected duplicate phone error, got %v", err)
	}

	ada, _ := repo.FindByID("ada")
	if ada.Phone != "1111111111" {
		t.Fatalf("expected failed update to preserve phone, got %q", ada.Phone)
	}
}

func TestSearchContactsMatchesNameOrPhoneCaseInsensitively(t *testing.T) {
	now := time.Now().UTC()
	repo := newFakeRepository(
		models.Contact{ID: "ada", Name: "Ada Lovelace", Phone: "1111111111", CreatedAt: now},
		models.Contact{ID: "grace", Name: "Grace Hopper", Phone: "2223334444", CreatedAt: now},
	)
	service := NewPhonebookService(repo)

	nameMatches := service.SearchContacts("hOP")
	if len(nameMatches) != 1 || nameMatches[0].ID != "grace" {
		t.Fatalf("expected name search to find Grace, got %#v", nameMatches)
	}

	phoneMatches := service.SearchContacts("(222) 333")
	if len(phoneMatches) != 1 || phoneMatches[0].ID != "grace" {
		t.Fatalf("expected phone search to find Grace, got %#v", phoneMatches)
	}
}

func TestValidationRules(t *testing.T) {
	service := NewPhonebookService(newFakeRepository())

	tests := []struct {
		name        string
		contactName string
		phone       string
		email       string
		wantErr     error
	}{
		{name: "missing name", contactName: " ", phone: "1111111111", wantErr: ErrNameRequired},
		{name: "short phone", contactName: "Ada", phone: "123", wantErr: ErrPhoneInvalid},
		{name: "invalid phone characters", contactName: "Ada", phone: "abcdefghij", wantErr: ErrPhoneInvalid},
		{name: "invalid email", contactName: "Ada", phone: "1111111111", email: "not-an-email", wantErr: ErrEmailInvalid},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := service.AddContact(test.contactName, test.phone, test.email)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("expected %v, got %v", test.wantErr, err)
			}
		})
	}
}
