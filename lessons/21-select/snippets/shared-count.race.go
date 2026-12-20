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
	}()

	seen := 0
	go func() {
		for range events {
			seen++ // written by this goroutine...
		}
	}()

	<-time.After(50 * time.Millisecond)
	fmt.Println("seen so far:", seen) // ...and read by main, with nothing in between
}
