package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"phonebook/models"
)

type Storage interface {
	Load() ([]models.Contact, error)
	Save(contacts []models.Contact) error
}

type JSONStorage struct {
	path string
}

func NewJSONStorage(path string) *JSONStorage {
	return &JSONStorage{path: path}
}

func (s *JSONStorage) Load() ([]models.Contact, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// First run: create a valid empty JSON file before returning.
			if err := s.Save([]models.Contact{}); err != nil {
				return nil, fmt.Errorf("storage.Load: create empty contacts file %q: %w", s.path, err)
			}

			return []models.Contact{}, nil
		}

		return nil, fmt.Errorf("storage.Load: read contacts file %q: %w", s.path, err)
	}
	if len(data) == 0 {
		return []models.Contact{}, nil
	}

	var contacts []models.Contact
	if err := json.Unmarshal(data, &contacts); err != nil {
		return nil, fmt.Errorf("storage.Load: parse contacts file %q: %w", s.path, err)
	}

	return contacts, nil
}

func (s *JSONStorage) Save(contacts []models.Contact) error {
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("storage.Save: create data directory %q: %w", directory, err)
	}

	data, err := json.MarshalIndent(contacts, "", "  ")
	if err != nil {
		return fmt.Errorf("storage.Save: encode contacts: %w", err)
	}
	data = append(data, '\n')

	// Keep the temp file in the same directory so rename is atomic.
	tempFile, err := os.CreateTemp(directory, ".contacts-*.tmp")
	if err != nil {
		return fmt.Errorf("storage.Save: create temp file in %q: %w", directory, err)
	}
	tempPath := tempFile.Name()

	defer func() {
		_ = os.Remove(tempPath)
	}()

	if _, err := tempFile.Write(data); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("storage.Save: write temp file %q: %w", tempPath, err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("storage.Save: close temp file %q: %w", tempPath, err)
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("storage.Save: replace contacts file %q: %w", s.path, err)
	}

	return nil
}
