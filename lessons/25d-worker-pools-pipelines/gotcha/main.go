package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	results := make(chan int, 3) // a slot for each worker
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for n := range jobs {
				results <- n * n
			}
		})
	}
	go func() {
		for n := 1; n <= 10; n++ {
			jobs <- n
		}
		close(jobs)
	}()

	wg.Wait() // wait for the workers to finish...
	close(results)
	sum := 0
	for sq := range results { // ...then add up what they sent
		sum += sq
	}
	fmt.Println("sum of squares:", sum)
}
