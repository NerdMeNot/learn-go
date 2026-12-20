package main

import (
	"fmt"
	"os"
)

// Mailer is the one thing Welcome needs: something that can send.
type Mailer interface {
	Send(to, subject string) error
}

// Welcome sends a welcome email to each new user and stops at the first failure.
func Welcome(m Mailer, users []string) error {
	for _, u := range users {
		if err := m.Send(u, "Welcome!"); err != nil {
			return fmt.Errorf("welcome %s: %w", u, err)
		}
	}
	return nil
}

// stdoutMailer is the program's Mailer for this demo: it prints instead of sending.
type stdoutMailer struct{}

func (stdoutMailer) Send(to, subject string) error {
	_, err := fmt.Fprintf(os.Stdout, "to %s: %s\n", to, subject)
	return err
}

func main() {
	if err := Welcome(stdoutMailer{}, []string{"ana@example.com"}); err != nil {
		fmt.Println(err)
	}
}
