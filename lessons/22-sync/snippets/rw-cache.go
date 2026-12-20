package main

import (
	"fmt"
	"sync"
)

// Prices is read far more often than it is written.
type Prices struct {
	mu     sync.RWMutex
	byName map[string]int
}

func (p *Prices) Get(name string) (int, bool) {
	p.mu.RLock() // many goroutines can hold the read lock at once
	defer p.mu.RUnlock()
	v, ok := p.byName[name]
	return v, ok
}

func (p *Prices) Set(name string, cents int) {
	p.mu.Lock() // a writer waits for every reader to leave, and keeps the others out
	defer p.mu.Unlock()
	p.byName[name] = cents
}

func main() {
	p := &Prices{byName: map[string]int{"tea": 250}}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1000 {
				p.Get("tea")
			}
		})
	}
	wg.Go(func() { p.Set("tea", 275) })
	wg.Wait()
	v, _ := p.Get("tea")
	fmt.Println("tea:", v)
}
