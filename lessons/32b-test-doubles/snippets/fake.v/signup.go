package signup

import (
	"errors"
	"fmt"
)

// UserStore is the part of the database that Register needs.
type UserStore interface {
	Exists(email string) (bool, error)
	Create(email string) error
}

// Mailer sends one email.
type Mailer interface {
	Send(to, subject string) error
}

// ErrTaken means the email is already registered.
var ErrTaken = errors.New("email already registered")

// Service registers users.
type Service struct {
	Users UserStore
	Mail  Mailer
}

// Register creates the user and sends a welcome email.
func (s *Service) Register(email string) error {
	exists, err := s.Users.Exists(email)
	if err != nil {
		return fmt.Errorf("register %s: %w", email, err)
	}
	if exists {
		return ErrTaken
	}
	if err := s.Users.Create(email); err != nil {
		return fmt.Errorf("register %s: %w", email, err)
	}
	return s.Mail.Send(email, "Welcome!")
}
