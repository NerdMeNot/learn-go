package main

import (
	"fmt"
	"runtime"
	"slices"
	"sync"
)

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())

	jobs := make(chan int)
	results := make(chan int)
	var wg sync.WaitGroup
	for range 3 { // three workers
		wg.Go(func() {
			for n := range jobs { // ends when jobs is closed
				results <- n * n
			}
		})
	}
	go func() {
		for n := 1; n <= 5; n++ {
			jobs <- n
		}
		close(jobs) // no more jobs: the workers' loops end
	}()
	go func() {
		wg.Wait()
		close(results) // every worker is done: the loop below ends
	}()

	var squares []int
	for sq := range results {
		squares = append(squares, sq)
	}
	slices.Sort(squares) // the workers finish in any order
	fmt.Println("squares:", squares)
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}
