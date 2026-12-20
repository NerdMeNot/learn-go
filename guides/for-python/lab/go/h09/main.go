package main

import (
	"fmt"
	"sync"
)

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 1_000_000 {
				count++ // read, add, write: two goroutines interleave
			}
		})
	}
	wg.Wait()
	fmt.Println(count)
}
