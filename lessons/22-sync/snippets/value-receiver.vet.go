package main

import (
	"fmt"
	"sync"
)

type Museum struct {
	mu       sync.Mutex // guards visitors
	visitors int
}

func (m Museum) Enter() { // the * is gone
	m.mu.Lock()
	defer m.mu.Unlock()
	m.visitors++
}

func main() {
	var m Museum
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				m.Enter()
			}
		})
	}
	wg.Wait()
	fmt.Println("visitors:", m.visitors)
}
