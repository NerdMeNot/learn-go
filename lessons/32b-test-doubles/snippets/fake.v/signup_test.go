package signup

import (
	"errors"
	"testing"
)

// memStore is a fake: a working UserStore, kept in a map instead of a database.
type memStore struct{ users map[string]bool }

func (m *memStore) Exists(email string) (bool, error) { return m.users[email], nil }

func (m *memStore) Create(email string) error {
	m.users[email] = true
	return nil
}

// discard is the smallest Mailer there is: it does nothing.
type discard struct{}

func (discard) Send(to, subject string) error { return nil }

func TestRegister(t *testing.T) {
	store := &memStore{users: map[string]bool{}}
	s := &Service{Users: store, Mail: discard{}}

	if err := s.Register("ana@example.com"); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if !store.users["ana@example.com"] {
		t.Errorf("store has %v, want ana@example.com", store.users)
	}
	err := s.Register("ana@example.com") // the same address again
	if !errors.Is(err, ErrTaken) {
		t.Errorf("second Register = %v, want ErrTaken", err)
	}
}
