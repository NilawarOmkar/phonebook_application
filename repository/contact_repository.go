package repository

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"phonebook/models"
	"phonebook/storage"
)

var (
	ErrContactNotFound = errors.New("contact not found")
	ErrDuplicateID     = errors.New("contact id already exists")
)

type ContactRepository interface {
	Add(contact models.Contact) error
	Update(contact models.Contact) error
	Delete(id string) error
	FindByID(id string) (*models.Contact, error)
	FindAll() []models.Contact
}

type InMemoryContactRepository struct {
	storage  storage.Storage
	contacts map[string]models.Contact
}

func NewContactRepository(storage storage.Storage) (*InMemoryContactRepository, error) {
	loadedContacts, err := storage.Load()
	if err != nil {
		return nil, fmt.Errorf("repository.NewContactRepository: load contacts: %w", err)
	}

	contacts := make(map[string]models.Contact, len(loadedContacts))
	for _, contact := range loadedContacts {
		if strings.TrimSpace(contact.ID) == "" {
			return nil, fmt.Errorf("repository.NewContactRepository: loaded contact has empty id")
		}
		if _, exists := contacts[contact.ID]; exists {
			return nil, fmt.Errorf("repository.NewContactRepository: duplicate loaded id %q: %w", contact.ID, ErrDuplicateID)
		}
		contacts[contact.ID] = contact
	}

	return &InMemoryContactRepository{
		storage:  storage,
		contacts: contacts,
	}, nil
}

func (r *InMemoryContactRepository) Add(contact models.Contact) error {
	if strings.TrimSpace(contact.ID) == "" {
		return fmt.Errorf("repository.Add: contact id is required")
	}
	if _, exists := r.contacts[contact.ID]; exists {
		return fmt.Errorf("repository.Add: contact %q: %w", contact.ID, ErrDuplicateID)
	}

	r.contacts[contact.ID] = contact
	if err := r.save(); err != nil {
		// Do not leave memory ahead of disk if persistence fails.
		delete(r.contacts, contact.ID)
		return fmt.Errorf("repository.Add: failed to persist contact %q: %w", contact.ID, err)
	}

	return nil
}

func (r *InMemoryContactRepository) Update(contact models.Contact) error {
	if strings.TrimSpace(contact.ID) == "" {
		return fmt.Errorf("repository.Update: contact id is required")
	}

	previous, exists := r.contacts[contact.ID]
	if !exists {
		return fmt.Errorf("repository.Update: contact %q: %w", contact.ID, ErrContactNotFound)
	}

	r.contacts[contact.ID] = contact
	if err := r.save(); err != nil {
		// Restore the previous value so callers see committed state only.
		r.contacts[contact.ID] = previous
		return fmt.Errorf("repository.Update: failed to persist contact %q: %w", contact.ID, err)
	}

	return nil
}

func (r *InMemoryContactRepository) Delete(id string) error {
	contact, exists := r.contacts[id]
	if !exists {
		return fmt.Errorf("repository.Delete: contact %q: %w", id, ErrContactNotFound)
	}

	delete(r.contacts, id)
	if err := r.save(); err != nil {
		// Reinsert the deleted contact if the file write did not commit.
		r.contacts[id] = contact
		return fmt.Errorf("repository.Delete: failed to persist contact %q: %w", id, err)
	}

	return nil
}

func (r *InMemoryContactRepository) FindByID(id string) (*models.Contact, error) {
	contact, exists := r.contacts[id]
	if !exists {
		return nil, fmt.Errorf("repository.FindByID: contact %q: %w", id, ErrContactNotFound)
	}

	return &contact, nil
}

func (r *InMemoryContactRepository) FindAll() []models.Contact {
	contacts := make([]models.Contact, 0, len(r.contacts))
	for _, contact := range r.contacts {
		contacts = append(contacts, contact)
	}
	sort.SliceStable(contacts, func(i, j int) bool {
		left := strings.ToLower(contacts[i].Name)
		right := strings.ToLower(contacts[j].Name)
		if left == right {
			return contacts[i].ID < contacts[j].ID
		}

		return left < right
	})

	return contacts
}

func (r *InMemoryContactRepository) save() error {
	if err := r.storage.Save(r.FindAll()); err != nil {
		return fmt.Errorf("repository.save: %w", err)
	}

	return nil
}
