package main

import (
	"fmt"
	"sync"
)

func main() {
	var results []int
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			results = append(results, i*i)
		})
	}
	wg.Wait()
	fmt.Println("results:", len(results), "of 100")
}
