package signup

import "testing"

// memStore is a fake: a working UserStore, kept in a map instead of a database.
type memStore struct{ users map[string]bool }

func (m *memStore) Exists(email string) (bool, error) { return m.users[email], nil }

func (m *memStore) Create(email string) error {
	m.users[email] = true
	return nil
}

func TestRegister(t *testing.T) {
	// Only the store is filled in. Mail is left empty: a nil interface.
	s := &Service{Users: &memStore{users: map[string]bool{}}}
	if err := s.Register("ana@example.com"); err != nil {
		t.Fatal(err)
	}
}
