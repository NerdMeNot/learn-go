package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  int
}

// NewCounter returns a Counter value: every caller gets a copy, lock included.
func NewCounter() Counter {
	c := Counter{}
	return c
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func main() {
	c := NewCounter()
	c.Inc()
	fmt.Println("n:", c.n)
}
