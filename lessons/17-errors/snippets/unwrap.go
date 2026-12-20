package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func readSettings() error {
	_, err := os.ReadFile("settings.json")
	if err != nil {
		return fmt.Errorf("read settings: %w", err)
	}
	return nil
}

func startServer() error {
	if err := readSettings(); err != nil {
		return fmt.Errorf("start server: %w", err)
	}
	return nil
}

func main() {
	err := startServer()
	fmt.Println("message:", err)
	fmt.Println("is fs.ErrNotExist:", errors.Is(err, fs.ErrNotExist))

	// Each %w adds a layer; errors.Unwrap peels one off.
	for e := err; e != nil; e = errors.Unwrap(e) {
		fmt.Printf("  %T\n", e)
	}
}
