package main

import (
	"fmt"
	"sync"
)

// The same two loops in two goroutines, adding to one int.
func main() {
	count := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 10_000_000 {
				count++
			}
		})
	}
	wg.Wait()
	fmt.Println("count =", count)
}
