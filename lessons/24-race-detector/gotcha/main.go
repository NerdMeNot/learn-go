package main

import (
	"fmt"
	"sync"
)

func main() {
	var (
		total int
		wg    sync.WaitGroup
	)
	// Four goroutines each add 1 to one shared total, 100,000 times.
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100_000 {
				total++
			}
		}()
	}
	wg.Wait()
	fmt.Println("total:", total)
}
