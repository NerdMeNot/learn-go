package main

import (
	"fmt"
	"sync"
)

func main() {
	hits := map[int]int{}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100000; i++ {
				hits[i%100]++
			}
		}()
	}
	wg.Wait()
	fmt.Println("hits[0]:", hits[0])
}
