package main

import (
	"fmt"
	"sync"
)

func count(total *int, n int, wg *sync.WaitGroup) {
	defer wg.Done()
	for range n {
		*total++ // each goroutine has its own int
	}
}

func main() {
	totals := make([]int, 2)
	var wg sync.WaitGroup
	for i := range totals {
		wg.Add(1)
		go count(&totals[i], 1000, &wg)
	}
	wg.Wait() // after Wait, reading every element is safe
	fmt.Println("total:", totals[0]+totals[1])
}
