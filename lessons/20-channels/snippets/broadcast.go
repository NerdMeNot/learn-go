package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	start := make(chan struct{}) // carries no values; only closing it matters
	var mu sync.Mutex
	var ready []int
	var wg sync.WaitGroup
	for id := range 3 {
		wg.Go(func() {
			<-start // every receiver is released by one close
			mu.Lock()
			ready = append(ready, id)
			mu.Unlock()
		})
	}
	close(start)
	wg.Wait()
	slices.Sort(ready)
	fmt.Println("released:", ready)
}
