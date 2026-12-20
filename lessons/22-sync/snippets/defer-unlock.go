package main

import (
	"errors"
	"fmt"
	"sync"
)

type Museum struct {
	mu     sync.Mutex
	inside int
}

func (m *Museum) Enter() error {
	m.mu.Lock()
	defer m.mu.Unlock() // runs on every way out
	if m.inside >= 2 {
		return errors.New("sorry, we're full")
	}
	m.inside++
	return nil
}

func main() {
	var m Museum
	for visitor := 1; visitor <= 4; visitor++ {
		fmt.Println("visitor", visitor, m.Enter())
	}
}
