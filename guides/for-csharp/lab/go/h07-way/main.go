package main

import (
	"fmt"
	"sync"
	"time"
)

func square(n int) int {
	time.Sleep(time.Duration(10*n) * time.Millisecond)
	return n * n
}

// The Go way: a WaitGroup to wait for the goroutines. Each one writes its own
// element, so nothing is shared. (A channel is the other common answer.)
func main() {
	results := make([]int, 3)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() { results[i] = square(i + 1) })
	}
	wg.Wait()
	fmt.Println("results:", results)
}
