package cli

import (
	"strings"
	"testing"
	"time"

	"phonebook/models"
)

type fakeService struct {
	contacts []models.Contact
}

func (f *fakeService) AddContact(name, phone, email string) error {
	f.contacts = append(f.contacts, models.Contact{
		ID:        "contact-1",
		Name:      name,
		Phone:     phone,
		Email:     email,
		CreatedAt: time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC),
	})
	return nil
}

func (f *fakeService) UpdateContact(id, name, phone, email string) error {
	return nil
}

func (f *fakeService) DeleteContact(id string) error {
	return nil
}

func (f *fakeService) SearchContacts(query string) []models.Contact {
	return f.contacts
}

func (f *fakeService) ListAll() []models.Contact {
	return f.contacts
}

func TestInterfaceAddListAndExitFlow(t *testing.T) {
	input := strings.NewReader("1\nOmkar Nilawar\n15551234567\nomkarnilawar04@gmail.com\n4\n6\n")
	var output strings.Builder

	app := NewInterface(&fakeService{}, input, &output)
	if err := app.Run(); err != nil {
		t.Fatalf("run cli: %v", err)
	}

	got := output.String()
	for _, want := range []string{"Contact added successfully.", "Omkar Nilawar", "omkarnilawar04@gmail.com", "Goodbye."} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected output to contain %q, got %q", want, got)
		}
	}
}
