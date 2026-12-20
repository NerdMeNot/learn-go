package main

import (
	"errors"
	"fmt"
	"strings"
)

var accounts = map[string]bool{}

var welcomeEmails = true // an off switch, in case the email provider is down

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
	if !welcomeEmails {
		return nil // emails are switched off, so we're done
	}
	return sendWelcome(email)
}

func signup(email string) error {
	if err := createAccount(email); err != nil {
		return fmt.Errorf("creating your account: %w", err)
	}
	return nil
}

func main() {
	for try := 1; try <= 2; try++ {
		if err := signup("gopher@example.com"); err != nil {
			fmt.Printf("try %d: signup failed: %v\n", try, err)
		} else {
			fmt.Printf("try %d: welcome!\n", try)
		}
	}
}
