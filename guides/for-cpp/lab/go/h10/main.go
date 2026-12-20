package main

import (
	"fmt"
	"sync"
)

// The same habit in Go: two goroutines add to one int with no lock. It
// compiles; count++ is a read, an add and a write, so updates are lost.
func main() {
	count := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 1_000_000 {
				count++
			}
		})
	}
	wg.Wait()
	fmt.Println("count =", count)
}
