package main

import (
	"fmt"
	"sync"
)

func main() {
	// A mutex guards the counter, as a pthread_mutex_t would.
	var mu sync.Mutex
	count := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 1000000 {
				mu.Lock()
				count++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("with a mutex:", count)

	// Or share nothing: each goroutine counts on its own and sends its total.
	totals := make(chan int)
	for range 2 {
		go func() {
			n := 0
			for range 1000000 {
				n++
			}
			totals <- n
		}()
	}
	fmt.Println("with a channel:", <-totals+<-totals)
}
