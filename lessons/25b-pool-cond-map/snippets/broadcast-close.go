package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	start := make(chan struct{})
	var mu sync.Mutex
	var started []int
	var wg sync.WaitGroup
	for id := range 3 {
		wg.Go(func() {
			<-start // every waiter is released by one close
			mu.Lock()
			started = append(started, id)
			mu.Unlock()
		})
	}
	close(start) // like Broadcast, but only once: a channel cannot be closed twice
	wg.Wait()
	slices.Sort(started)
	fmt.Println("started:", started)
}
