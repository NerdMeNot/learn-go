package main

import (
	"fmt"
	"runtime"
	"time"
)

func ask() <-chan string {
	ch := make(chan string, 1) // room for one reply
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch <- "on my way"
	}()
	return ch
}

func main() {
	for range 3 {
		select {
		case msg := <-ask():
			fmt.Println(msg)
		case <-time.After(10 * time.Millisecond):
			fmt.Println("taking the bus")
		}
	}
	time.Sleep(200 * time.Millisecond) // every friend has replied by now
	fmt.Println("goroutines left behind:", runtime.NumGoroutine()-1)
}
