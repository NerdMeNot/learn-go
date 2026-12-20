package main

import (
	"fmt"
	"sync"
)

func main() {
	results := make([]int, 100) // one element per goroutine, made before they start
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			results[i] = i * i // each goroutine writes only its own element
		})
	}
	wg.Wait()
	fmt.Println("results:", len(results), "of 100; last:", results[99])
}
