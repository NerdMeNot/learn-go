// Package mocks has an interface, a function that uses it, and a test with a generated mock.
package mocks

//go:generate go tool mockgen -source=store.go -destination=mock_store_test.go -package=mocks

// Store looks up users.
type Store interface {
	Name(id int) (string, error)
}

// Greeting greets user id, or a stranger when the store does not know them.
func Greeting(s Store, id int) string {
	name, err := s.Name(id)
	if err != nil {
		return "Hello, stranger"
	}
	return "Hello, " + name
}
