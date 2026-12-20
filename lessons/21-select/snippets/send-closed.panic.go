package main

import (
	"fmt"
	"time"
)

func main() {
	results := make(chan int, 1)
	quit := make(chan struct{})

	go func() {
		time.Sleep(10 * time.Millisecond)
		close(results) // the receiving side "cleans up" by closing results
	}()

	time.Sleep(50 * time.Millisecond)
	select {
	case results <- 1: // a send case on a closed channel is ready, and panics
		fmt.Println("sent")
	case <-quit:
		fmt.Println("quit")
	}
}
