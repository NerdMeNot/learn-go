package signup

import (
	"errors"
	"slices"
	"testing"
)

// memStore is a fake: a working UserStore, kept in a map instead of a database.
type memStore struct{ users map[string]bool }

func (m *memStore) Exists(email string) (bool, error) { return m.users[email], nil }

func (m *memStore) Create(email string) error {
	m.users[email] = true
	return nil
}

// spyMailer is a spy: it sends nothing, and writes down each call.
type spyMailer struct{ sent []string }

func (s *spyMailer) Send(to, subject string) error {
	s.sent = append(s.sent, to+": "+subject)
	return nil
}

func TestRegisterSendsWelcome(t *testing.T) {
	mail := &spyMailer{}
	s := &Service{Users: &memStore{users: map[string]bool{}}, Mail: mail}

	if err := s.Register("ana@example.com"); err != nil {
		t.Fatal(err)
	}
	err := s.Register("ana@example.com") // taken: no second mail
	if !errors.Is(err, ErrTaken) {
		t.Fatalf("second Register = %v, want ErrTaken", err)
	}
	want := []string{"ana@example.com: Welcome!"}
	if !slices.Equal(mail.sent, want) {
		t.Errorf("sent %q, want %q", mail.sent, want)
	}
	t.Logf("the spy recorded: %q", mail.sent)
}
