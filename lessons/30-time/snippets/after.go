package main

import (
	"fmt"
	"time"
)

func slowLookup() <-chan string {
	ch := make(chan string, 1) // buffered, so the sender can finish even if nobody waits
	go func() {
		time.Sleep(500 * time.Millisecond)
		ch <- "result"
	}()
	return ch
}

func main() {
	select {
	case r := <-slowLookup():
		fmt.Println("got", r)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("timed out after 50ms")
	}
}
