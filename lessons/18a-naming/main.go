package main

import (
	"errors"
	"fmt"
)

// ErrNotFound is what Find returns when no account has the ID.
var ErrNotFound = errors.New("account not found")

const maxOwnerLen = 20 // mixedCaps, not MAX_OWNER_LEN

type Account struct {
	ID    int    // exported: starts with a capital; ID, not Id
	owner string // unexported: only this package can touch it
}

// Owner is the getter: no Get in front.
func (a *Account) Owner() string { return a.owner }

func (a *Account) SetOwner(name string) error {
	if len(name) > maxOwnerLen {
		return fmt.Errorf("owner %q: longer than %d bytes", name, maxOwnerLen)
	}
	a.owner = name
	return nil
}

type Store struct {
	byID map[int]*Account
}

func (s *Store) Find(id int) (*Account, error) {
	a, ok := s.byID[id]
	if !ok {
		return nil, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return a, nil
}

func main() {
	s := &Store{byID: map[int]*Account{7: {ID: 7}}}
	a, _ := s.Find(7)
	fmt.Println("set owner:", a.SetOwner("Ana"))
	fmt.Println("owner:", a.Owner())
	fmt.Println("too long:", a.SetOwner("Anastasia Konstantinova"))

	_, err := s.Find(8)
	fmt.Println("error:", err)
	fmt.Println("not found?", errors.Is(err, ErrNotFound))
}
