package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

var stop atomic.Bool // safe to set in one goroutine and read in another

func main() {
	done := make(chan int)
	go func() {
		n := 0
		for !stop.Load() {
			n++
		}
		done <- n
	}()
	time.Sleep(10 * time.Millisecond)
	stop.Store(true)
	fmt.Println("worker stopped:", <-done > 0)
}
