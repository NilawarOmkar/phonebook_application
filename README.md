# Phonebook Application

A CLI-based Phonebook application written in Go. It supports adding, updating, deleting, listing, and searching contacts without backend frameworks or REST APIs.

The project is intentionally small, but it uses a layered backend-style design so each part can be tested and replaced independently.

## Requirements

- Go 1.24 or newer

## Install Go

First check whether Go is already installed:

```bash
go version
```

If the command is not found, install Go from the official download page:

```text
https://go.dev/doc/install
```

Linux:

```bash
# Download the Linux archive from https://go.dev/dl/
# Replace the filename below with the version you downloaded.
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.24.4.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
source ~/.profile
go version
```

macOS:

Download the `.pkg` installer from `https://go.dev/dl/`, run it, then open a new terminal and verify:

```bash
go version
```

Windows:

Download the `.msi` installer from `https://go.dev/dl/`, run it, then open a new Command Prompt or PowerShell window and verify:

```powershell
go version
```

## Run

Start the interactive CLI:

```bash
go run .
```

Use a custom JSON file:

```bash
go run . --file ./data/demo-contacts.json
```

You can also set `PHONEBOOK_DATA_FILE` to override the default storage path.

```bash
PHONEBOOK_DATA_FILE=./data/demo-contacts.json go run .
```

The menu supports:

- Add contact
- Update contact
- Delete contact
- List contacts
- Search contacts
- Exit

## Test

```bash
go test ./...
```

If your Go build cache is not writable in a sandboxed environment, use:

```bash
GOCACHE=/tmp/go-cache go test ./...
```

## Architecture

```text
phonebook/
├── main.go
├── config/
│   └── config.go
├── models/
│   └── contact.go
├── storage/
│   └── json_storage.go
├── repository/
│   └── contact_repository.go
├── service/
│   └── phonebook_service.go
├── cli/
│   └── interface.go
├── data/
│   └── contacts.json
├── go.mod
└── README.md
```

Dependency flow:

```text
main.go
  -> CLI
      -> Service
          -> Repository
              -> Storage interface
                  -> JSONStorage
```

Each layer only depends on the layer directly below it:

- `models`: Contact data model and UUID/timestamp constructor.
- `storage`: `Storage` interface plus JSON file implementation.
- `repository`: In-memory `map[string]Contact` with CRUD operations and persistence after mutations.
- `service`: Business rules, validation, duplicate phone checks, and search.
- `cli`: Menu rendering, input handling, and output formatting.
- `main`: Manual dependency injection and application startup.

## Data Storage

Contacts are stored in `data/contacts.json` by default. The file is auto-created on first run.

Example:

```json
[
  {
    "id": "6d07e6eb-8f88-450e-958a-0a5e338d2e6b",
    "name": "Ada Lovelace",
    "phone": "15551234567",
    "email": "ada@example.com",
    "created_at": "2026-05-19T12:00:00Z"
  }
]
```

Writes are atomic: the storage layer writes the full JSON payload to a temporary file in the same directory, then renames it over the main file. This avoids leaving a partially written file if a write fails midway.

## Validation Rules

- Name is required after trimming and whitespace normalization.
- Name must be at most 100 characters.
- Phone is required and stored as digits only.
- Phone accepts common separators on input: spaces, dashes, dots, parentheses, and a leading `+`.
- Phone must normalize to 10-15 digits.
- Phone numbers must be unique.
- Email is optional, lowercased, and validated with Go's `net/mail`.
- Search is case-insensitive by name and digit-normalized by phone.

## Design Decisions

- No REST APIs and no backend frameworks, matching the problem statement.
- Go standard library only. UUID v4 IDs are generated with `crypto/rand`, avoiding an external dependency while keeping reliable unique IDs.
- Interfaces are defined at storage, repository, and service boundaries to make layers independently testable.
- The repository uses `map[string]Contact` for O(1) lookup by contact ID.
- The service owns business rules, so the CLI contains no validation or persistence logic.
- Errors are wrapped with operation context using `%w`, which preserves root causes for tests and debugging.
- Contacts are listed in name order for predictable output.

## Tests Included

- `service` tests cover sanitization, validation, duplicate phone detection, update rules, and search.
- `repository` tests use a mock storage implementation to verify persistence calls and rollback on save failure.
- `storage` tests verify auto-create behavior and JSON round-trip persistence.
- `cli` tests simulate menu input and verify rendered output.

## Assumptions and Trade-offs

- This is a single-user local CLI application.
- The JSON file is the source of truth.
- Blank fields during update mean "keep existing value"; clearing an email is not implemented.
- Concurrent writes from multiple running processes are out of scope.
- With more time, the next steps would be file locking for multi-process safety, pagination for large contact lists, and an alternate storage implementation such as SQLite.
