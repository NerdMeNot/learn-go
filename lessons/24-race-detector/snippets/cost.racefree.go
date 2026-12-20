package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	counts := map[int]int{}
	start := time.Now()
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := range 250_000 {
				mu.Lock()
				counts[(g*250_000+i)%1000]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("keys:", len(counts))
	fmt.Println("took:", time.Since(start).Round(time.Millisecond))
}
