package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	start := make(chan struct{}) // a channel: close(start) below releases every goroutine at once
	var mu sync.Mutex
	var seen []int
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // wait until the loop has finished
			mu.Lock()
			seen = append(seen, i)
			mu.Unlock()
		}()
	}
	close(start)
	wg.Wait()
	slices.Sort(seen)
	fmt.Println("seen:", seen)
}
