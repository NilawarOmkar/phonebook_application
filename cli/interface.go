package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"phonebook/models"
	"phonebook/service"
)

type Interface struct {
	service service.PhonebookService
	scanner *bufio.Scanner
	out     io.Writer
}

func NewInterface(service service.PhonebookService, input io.Reader, output io.Writer) *Interface {
	return &Interface{
		service: service,
		scanner: bufio.NewScanner(input),
		out:     output,
	}
}

func (i *Interface) Run() error {
	for {
		i.renderMenu()

		choice, ok, err := i.readLine("Select option: ")
		if err != nil {
			return fmt.Errorf("cli.Run: read option: %w", err)
		}
		if !ok {
			return nil
		}

		switch strings.TrimSpace(strings.ToLower(choice)) {
		case "1":
			i.addContact()
		case "2":
			i.updateContact()
		case "3":
			i.deleteContact()
		case "4":
			i.renderContacts(i.service.ListAll())
		case "5":
			i.searchContacts()
		case "6", "q", "quit", "exit":
			fmt.Fprintln(i.out, "Goodbye.")
			return nil
		default:
			fmt.Fprintln(i.out, "Invalid option. Please choose 1-6.")
		}
	}
}

func (i *Interface) renderMenu() {
	fmt.Fprintln(i.out)
	fmt.Fprintln(i.out, "Phonebook")
	fmt.Fprintln(i.out, "1. Add contact")
	fmt.Fprintln(i.out, "2. Update contact")
	fmt.Fprintln(i.out, "3. Delete contact")
	fmt.Fprintln(i.out, "4. List contacts")
	fmt.Fprintln(i.out, "5. Search contacts")
	fmt.Fprintln(i.out, "6. Exit")
}

func (i *Interface) addContact() {
	name, ok := i.mustReadLine("Name: ")
	if !ok {
		return
	}
	phone, ok := i.mustReadLine("Phone: ")
	if !ok {
		return
	}
	email, ok := i.mustReadLine("Email (optional): ")
	if !ok {
		return
	}

	if err := i.service.AddContact(name, phone, email); err != nil {
		fmt.Fprintf(i.out, "Error: %v\n", err)
		return
	}

	fmt.Fprintln(i.out, "Contact added successfully.")
}

func (i *Interface) updateContact() {
	id, ok := i.mustReadLine("Contact ID: ")
	if !ok {
		return
	}
	// Blank fields are passed through so the service can keep existing values.
	name, ok := i.mustReadLine("New name (leave blank to keep): ")
	if !ok {
		return
	}
	phone, ok := i.mustReadLine("New phone (leave blank to keep): ")
	if !ok {
		return
	}
	email, ok := i.mustReadLine("New email (leave blank to keep): ")
	if !ok {
		return
	}

	if err := i.service.UpdateContact(id, name, phone, email); err != nil {
		fmt.Fprintf(i.out, "Error: %v\n", err)
		return
	}

	fmt.Fprintln(i.out, "Contact updated successfully.")
}

func (i *Interface) deleteContact() {
	id, ok := i.mustReadLine("Contact ID: ")
	if !ok {
		return
	}

	if err := i.service.DeleteContact(id); err != nil {
		fmt.Fprintf(i.out, "Error: %v\n", err)
		return
	}

	fmt.Fprintln(i.out, "Contact deleted successfully.")
}

func (i *Interface) searchContacts() {
	query, ok := i.mustReadLine("Search query: ")
	if !ok {
		return
	}

	i.renderContacts(i.service.SearchContacts(query))
}

func (i *Interface) renderContacts(contacts []models.Contact) {
	if len(contacts) == 0 {
		fmt.Fprintln(i.out, "No contacts found.")
		return
	}

	writer := tabwriter.NewWriter(i.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tName\tPhone\tEmail\tCreated")
	for _, contact := range contacts {
		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\n",
			contact.ID,
			contact.Name,
			contact.Phone,
			displayValue(contact.Email),
			contact.CreatedAt.Format("2006-01-02 15:04"),
		)
	}
	_ = writer.Flush()
}

func (i *Interface) mustReadLine(prompt string) (string, bool) {
	value, ok, err := i.readLine(prompt)
	if err != nil {
		fmt.Fprintf(i.out, "Error: %v\n", err)
		return "", false
	}

	return value, ok
}

func (i *Interface) readLine(prompt string) (string, bool, error) {
	fmt.Fprint(i.out, prompt)
	if !i.scanner.Scan() {
		if err := i.scanner.Err(); err != nil {
			return "", false, err
		}

		return "", false, nil
	}

	return i.scanner.Text(), true, nil
}

func displayValue(value string) string {
	if value == "" {
		return "-"
	}

	return value
}
