package main

import "fmt"

type Store interface {
	Get(key string) (string, bool)
}

type MemStore struct {
	data map[string]string
}

func (m *MemStore) Get(key string) (string, bool) { v, ok := m.data[key]; return v, ok }
func (m *MemStore) Len() int                      { return len(m.data) }

// NewMemStore returns the interface, hiding everything else MemStore can do.
func NewMemStore() Store {
	return &MemStore{data: map[string]string{"ana": "admin"}}
}

func main() {
	s := NewMemStore()
	fmt.Println(s.Get("ana"))
	fmt.Println("entries:", s.Len())
}
