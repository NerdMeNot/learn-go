package main

import (
	"fmt"
	"time"
)

func main() {
	events := make(chan int)
	go func() {
		for i := range 1000 {
			events <- i
		}
		close(events)
	}()

	result := make(chan int)
	go func() {
		seen := 0 // only this goroutine touches seen
		for range events {
			seen++
		}
		result <- seen // and hands the total over on a channel
	}()

	select {
	case n := <-result:
		fmt.Println("seen:", n)
	case <-time.After(time.Second):
		fmt.Println("gave up waiting")
	}
}
