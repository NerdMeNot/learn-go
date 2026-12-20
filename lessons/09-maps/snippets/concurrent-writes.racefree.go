package main

import (
	"fmt"
	"sync"
)

// Counter is a map that several goroutines can use at once: every access
// holds the mutex.
type Counter struct {
	mu   sync.Mutex
	hits map[string]int
}

func (c *Counter) Add(page string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hits[page]++
}

func main() {
	c := &Counter{hits: map[string]int{}}
	var wg sync.WaitGroup
	for _, page := range []string{"/home", "/about", "/home"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Add(page)
		}()
	}
	wg.Wait()
	fmt.Println("/home:", c.hits["/home"], "/about:", c.hits["/about"])
}
