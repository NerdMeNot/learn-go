package main

import (
	"fmt"
	"sync"
)

type Stats struct {
	mu   sync.Mutex
	hits int
}

// A value receiver copies the struct, and the lock inside it.
func (s Stats) Hits() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits
}

func main() {
	var s Stats
	fmt.Println("hits:", s.Hits())
}
