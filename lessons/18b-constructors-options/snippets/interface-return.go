package main

import "fmt"

type Store interface {
	Get(key string) (string, bool)
}

type MemStore struct {
	data map[string]string
}

func (m *MemStore) Get(key string) (string, bool) {
	v, ok := m.data[key]
	return v, ok
}

func (m *MemStore) Len() int { return len(m.data) }

// NewMemStore returns the concrete type. It still fits anywhere a Store is wanted.
func NewMemStore() *MemStore {
	return &MemStore{data: map[string]string{"ana": "admin"}}
}

func greet(s Store, user string) string {
	role, _ := s.Get(user)
	return user + " is " + role
}

func main() {
	s := NewMemStore()
	fmt.Println(greet(s, "ana"))
	fmt.Println("entries:", s.Len())
}
