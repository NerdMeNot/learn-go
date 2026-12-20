package main

import (
	"fmt"
	"runtime"
	"time"
)

// sum starts a goroutine that adds up whatever is sent on the channel it returns.
func sum(result chan<- int) chan<- int {
	in := make(chan int)
	go func() {
		total := 0
		for v := range in { // ends only when in is closed
			total += v
		}
		result <- total
	}()
	return in
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 10 {
		result := make(chan int, 1)
		in := sum(result)
		in <- 1
		in <- 2
		close(in) // the sender closes: the goroutine's loop ends
		<-result
	}
	time.Sleep(50 * time.Millisecond) // give finished goroutines time to exit
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}
