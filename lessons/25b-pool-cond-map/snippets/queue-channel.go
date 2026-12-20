package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	q := make(chan int, 2) // the bounded queue from the top of the page, in one line
	var wg sync.WaitGroup
	for p := range 2 {
		wg.Go(func() {
			for i := range 50 {
				q <- p*100 + i // waits while the queue is full
			}
		})
	}
	sums := make([]int, 2)
	for c := range 2 {
		wg.Go(func() {
			for range 50 {
				sums[c] += <-q // waits while it is empty
			}
		})
	}
	wg.Wait()
	fmt.Println("total of the 100 items:", sums[0]+sums[1])

	// What a Cond cannot do: give up after a while.
	full := make(chan int, 1)
	full <- 1
	select {
	case full <- 2:
		fmt.Println("put")
	case <-time.After(10 * time.Millisecond):
		fmt.Println("the queue stayed full for 10ms: gave up")
	}
}
