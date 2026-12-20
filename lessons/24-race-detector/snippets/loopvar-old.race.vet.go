//go:build go1.21

package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	var (
		mu   sync.Mutex
		seen []int
		wg   sync.WaitGroup
	)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			seen = append(seen, i) // reads the loop's one i, which the loop keeps changing
			mu.Unlock()
		}()
	}
	wg.Wait()
	slices.Sort(seen)
	fmt.Println("seen:", seen)
}
