package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"phonebook/models"
)

func TestJSONStorageLoadCreatesFileAndRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "contacts.json")
	storage := NewJSONStorage(path)

	contacts, err := storage.Load()
	if err != nil {
		t.Fatalf("load missing file: %v", err)
	}
	if len(contacts) != 0 {
		t.Fatalf("expected empty contact list, got %#v", contacts)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected load to create storage file: %v", err)
	}

	want := []models.Contact{{
		ID:        "contact-1",
		Name:      "Ada Lovelace",
		Phone:     "15551234567",
		Email:     "ada@example.com",
		CreatedAt: time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC),
	}}
	if err := storage.Save(want); err != nil {
		t.Fatalf("save contacts: %v", err)
	}

	got, err := storage.Load()
	if err != nil {
		t.Fatalf("reload contacts: %v", err)
	}
	if len(got) != 1 || got[0].ID != want[0].ID || got[0].Name != want[0].Name {
		t.Fatalf("expected saved contact to round trip, got %#v", got)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read JSON file: %v", err)
	}
	if !strings.Contains(string(data), `"name": "Ada Lovelace"`) {
		t.Fatalf("expected pretty JSON output, got %s", data)
	}
}
