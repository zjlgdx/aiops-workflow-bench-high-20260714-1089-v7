package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type todo struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
	Title  string `json:"title"`
}

func main() {
	if err := run(os.Args[1:], os.Getenv("TODO_DB"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, errUsage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

var errUsage = errors.New("usage: todo <add|list|done>")

func run(args []string, database string, stdout io.Writer) error {
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(stdout, "todo-bench seed")
		return nil
	}
	if len(args) == 2 && args[0] == "add" {
		return add(database, args[1], stdout)
	}
	if len(args) == 1 && args[0] == "list" {
		return list(database, stdout)
	}
	return errUsage
}

func add(database, title string, stdout io.Writer) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("title must not be empty")
	}
	if strings.ContainsAny(title, "\t\r\n") {
		return errors.New("title must not contain tabs or newlines")
	}

	todos, err := load(database)
	if err != nil {
		return err
	}
	id := nextID(todos)
	todos = append(todos, todo{ID: id, Status: "active", Title: title})
	if err := save(database, todos); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "added %d\n", id)
	return nil
}

func list(database string, stdout io.Writer) error {
	todos, err := load(database)
	if err != nil {
		return err
	}
	sort.SliceStable(todos, func(i, j int) bool {
		return todos[i].ID < todos[j].ID
	})
	for _, item := range todos {
		fmt.Fprintf(stdout, "%d\t%s\t%s\n", item.ID, item.Status, item.Title)
	}
	return nil
}

func load(database string) ([]todo, error) {
	if database == "" {
		return nil, errors.New("TODO_DB must be set")
	}
	file, err := os.Open(database)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer file.Close()

	var todos []todo
	if err := json.NewDecoder(file).Decode(&todos); errors.Is(err, io.EOF) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("read database: %w", err)
	}
	return todos, nil
}

func nextID(todos []todo) int {
	next := 1
	for _, item := range todos {
		if item.ID >= next {
			next = item.ID + 1
		}
	}
	return next
}

func save(database string, todos []todo) error {
	directory := filepath.Dir(database)
	file, err := os.CreateTemp(directory, ".todo-*")
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	temporary := file.Name()
	defer os.Remove(temporary)

	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("secure database: %w", err)
	}
	if err := json.NewEncoder(file).Encode(todos); err != nil {
		file.Close()
		return fmt.Errorf("write database: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	if err := os.Rename(temporary, database); err != nil {
		return fmt.Errorf("replace database: %w", err)
	}
	return nil
}
