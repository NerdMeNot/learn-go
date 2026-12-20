package main

import (
	"errors"
	"fmt"
	"strings"
)

var accounts = map[string]bool{}

type EmailError struct{ Message string }

func (e *EmailError) Error() string { return e.Message }

func sendWelcome(email string) *EmailError {
	if !strings.Contains(email, "@") {
		return &EmailError{"we couldn't email you"}
	}
	return nil
}

func createAccount(email string) error {
	if accounts[email] {
		return errors.New("that email is already taken")
	}
	accounts[email] = true // saved!
	return sendWelcome(email)
}

func signup(email string) error {
	if err := createAccount(email); err != nil {
		return fmt.Errorf("creating your account: %w", err)
	}
	return nil
}

func main() {
	err := signup("gopher@example.com")

	fmt.Printf("at the top:   %T\n", err)
	fmt.Printf("one layer in: %T\n", errors.Unwrap(err))
	fmt.Printf("is that nil?  %v\n", errors.Unwrap(err) == nil)
}
