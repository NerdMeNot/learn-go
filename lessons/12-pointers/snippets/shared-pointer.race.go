package main

import (
	"fmt"
	"sync"
)

func count(total *int, n int, wg *sync.WaitGroup) {
	defer wg.Done()
	for range n {
		*total++ // every goroutine writes the same int
	}
}

func main() {
	total := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go count(&total, 1000, &wg)
	}
	wg.Wait()
	fmt.Println("total:", total)
}
