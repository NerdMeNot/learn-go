package main

import (
	"fmt"
	"sync"
)

// Visits counts page views. Its mutex guards byPage: lock before touching it.
type Visits struct {
	mu     sync.Mutex
	byPage map[string]int
}

func NewVisits() *Visits {
	return &Visits{byPage: map[string]int{}}
}

func (v *Visits) Record(page string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.byPage[page]++
}

func (v *Visits) Count(page string) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.byPage[page]
}

func main() {
	visits := NewVisits()
	var wg sync.WaitGroup
	for range 4 { // four goroutines record at the same time
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 1000 {
				visits.Record("/home")
				if i%2 == 0 {
					visits.Record("/about")
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("/home:", visits.Count("/home"))
	fmt.Println("/about:", visits.Count("/about"))
}
