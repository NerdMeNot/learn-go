package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

// loadLimit reads a number from a file. Every step that can fail returns an error, and
// each one is handled where it happens, with context added on the way up.
func loadLimit(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("load limit: %w", err)
	}
	n, err := strconv.Atoi(string(data))
	if err != nil {
		return 0, fmt.Errorf("load limit from %s: %w", path, err)
	}
	return n, nil
}

func main() {
	_, err := loadLimit("limit.txt")
	fmt.Println("error:", err)

	// The original error is still inside, and can be tested for.
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("no limit file: using the default, 100")
	}

	os.WriteFile("limit.txt", []byte("ten"), 0o644)
	_, err = loadLimit("limit.txt")
	fmt.Println("error:", err)
}
