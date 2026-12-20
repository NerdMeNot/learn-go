package signup

import (
	"errors"
	"testing"
)

// downStore is a stub: every call gives the same canned answer, an error.
type downStore struct{ err error }

func (d downStore) Exists(string) (bool, error) { return false, d.err }
func (d downStore) Create(string) error         { return d.err }

type discard struct{}

func (discard) Send(to, subject string) error { return nil }

func TestRegisterStoreDown(t *testing.T) {
	refused := errors.New("connection refused")
	s := &Service{Users: downStore{err: refused}, Mail: discard{}}

	err := s.Register("ana@example.com")
	if !errors.Is(err, refused) {
		t.Fatalf("Register = %v, want it to wrap %v", err, refused)
	}
	t.Log("Register returned:", err)
}
