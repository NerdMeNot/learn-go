package main

import "fmt"

type UserStore interface {
	Exists(email string) (bool, error)
	Create(email string) error
}

// A fake with a typo in one method name: it does not have Create.
type memStore struct{ users map[string]bool }

func (m *memStore) Exists(email string) (bool, error) { return m.users[email], nil }
func (m *memStore) Craete(email string) error         { m.users[email] = true; return nil }

func main() {
	var s UserStore = &memStore{users: map[string]bool{}}
	fmt.Println(s)
}
