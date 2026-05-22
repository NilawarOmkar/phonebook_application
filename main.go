package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"phonebook/cli"
	"phonebook/config"
	"phonebook/repository"
	"phonebook/service"
	"phonebook/storage"
)

func main() {
	dataFile := flag.String("file", configuredStoragePath(), "path to the contacts JSON file")
	flag.Parse()

	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "unexpected arguments: %s\n", strings.Join(flag.Args(), " "))
		os.Exit(1)
	}

	// Wire dependencies from persistence up to the user interface.
	store := storage.NewJSONStorage(*dataFile)
	contactRepository, err := repository.NewContactRepository(store)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	phonebookService := service.NewPhonebookService(contactRepository)
	app := cli.NewInterface(phonebookService, os.Stdin, os.Stdout)

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func configuredStoragePath() string {
	if path := strings.TrimSpace(os.Getenv(config.StoragePathEnv)); path != "" {
		return path
	}

	return config.DefaultStoragePath
}
