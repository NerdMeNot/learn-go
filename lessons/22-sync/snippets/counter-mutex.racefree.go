package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	visitors := 0

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100_000 {
				mu.Lock()
				visitors++ // only one goroutine at a time gets here
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("visitors:", visitors)
}
