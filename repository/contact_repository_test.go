package repository

import (
	"errors"
	"testing"
	"time"

	"phonebook/models"
)

type mockStorage struct {
	loaded    []models.Contact
	saved     []models.Contact
	saveCalls int
	loadErr   error
	saveErr   error
}

func (m *mockStorage) Load() ([]models.Contact, error) {
	if m.loadErr != nil {
		return nil, m.loadErr
	}

	return append([]models.Contact(nil), m.loaded...), nil
}

func (m *mockStorage) Save(contacts []models.Contact) error {
	m.saveCalls++
	if m.saveErr != nil {
		return m.saveErr
	}

	m.saved = append([]models.Contact(nil), contacts...)
	return nil
}

func TestRepositoryAddDeleteAndPersist(t *testing.T) {
	store := &mockStorage{}
	repo, err := NewContactRepository(store)
	if err != nil {
		t.Fatalf("new repository: %v", err)
	}

	contact := models.Contact{
		ID:        "contact-1",
		Name:      "Ada Lovelace",
		Phone:     "15551234567",
		Email:     "ada@example.com",
		CreatedAt: time.Now().UTC(),
	}

	if err := repo.Add(contact); err != nil {
		t.Fatalf("add contact: %v", err)
	}
	if store.saveCalls != 1 {
		t.Fatalf("expected one save after add, got %d", store.saveCalls)
	}
	if len(store.saved) != 1 || store.saved[0].ID != contact.ID {
		t.Fatalf("expected saved contact, got %#v", store.saved)
	}

	found, err := repo.FindByID(contact.ID)
	if err != nil {
		t.Fatalf("find contact: %v", err)
	}
	if found.Name != contact.Name {
		t.Fatalf("expected %q, got %q", contact.Name, found.Name)
	}

	if err := repo.Delete(contact.ID); err != nil {
		t.Fatalf("delete contact: %v", err)
	}
	if store.saveCalls != 2 {
		t.Fatalf("expected second save after delete, got %d", store.saveCalls)
	}
	if len(repo.FindAll()) != 0 {
		t.Fatalf("expected repository to be empty after delete")
	}
}

func TestRepositoryRollsBackWhenSaveFails(t *testing.T) {
	store := &mockStorage{saveErr: errors.New("disk full")}
	repo, err := NewContactRepository(store)
	if err != nil {
		t.Fatalf("new repository: %v", err)
	}

	contact := models.Contact{
		ID:        "contact-1",
		Name:      "Ada Lovelace",
		Phone:     "15551234567",
		CreatedAt: time.Now().UTC(),
	}

	if err := repo.Add(contact); err == nil {
		t.Fatal("expected add to fail when storage save fails")
	}
	if len(repo.FindAll()) != 0 {
		t.Fatalf("expected failed add to roll back in-memory state")
	}
}

func TestRepositoryRejectsDuplicateLoadedIDs(t *testing.T) {
	store := &mockStorage{loaded: []models.Contact{
		{ID: "duplicate", Name: "Ada", Phone: "1111111111"},
		{ID: "duplicate", Name: "Grace", Phone: "2222222222"},
	}}

	_, err := NewContactRepository(store)
	if !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("expected duplicate id error, got %v", err)
	}
}
