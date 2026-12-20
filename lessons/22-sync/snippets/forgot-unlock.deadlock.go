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
	if m.inside >= 2 { // a very small museum
		return errors.New("sorry, we're full") // leaves with the lock still held
	}
	m.inside++
	m.mu.Unlock()
	return nil
}

func main() {
	var m Museum
	for visitor := 1; visitor <= 4; visitor++ {
		fmt.Println("visitor", visitor, m.Enter())
	}
}
