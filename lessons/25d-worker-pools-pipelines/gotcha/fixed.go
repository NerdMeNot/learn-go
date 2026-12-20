package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	results := make(chan int, 3)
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
	go func() {
		wg.Wait() // waiting happens beside the reading, not before it
		close(results)
	}()

	sum := 0
	for sq := range results { // reading starts at once, so no worker waits for room
		sum += sq
	}
	fmt.Println("sum of squares:", sum)
}
