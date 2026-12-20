package main

import (
	"errors"
	"fmt"
	"strconv"
)

// ErrOutOfRange is a sentinel error: one value that callers can check for.
var ErrOutOfRange = errors.New("port out of range")

// parsePort returns the port, or an error saying what went wrong.
func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("parse port %q: %w", s, ErrOutOfRange)
	}
	return n, nil
}

func main() {
	for _, s := range []string{"8080", "eighty", "70000"} {
		port, err := parsePort(s)
		if errors.Is(err, ErrOutOfRange) {
			fmt.Println("out of range:", err)
			continue
		}
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("port:", port)
	}
}
