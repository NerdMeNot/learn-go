package main

import (
	"fmt"
	"time"
)

var stop bool // set by main, read by the worker

func main() {
	done := make(chan int)
	go func() {
		n := 0
		for !stop {
			n++
		}
		done <- n
	}()
	time.Sleep(10 * time.Millisecond)
	stop = true
	fmt.Println("worker stopped:", <-done > 0)
}
