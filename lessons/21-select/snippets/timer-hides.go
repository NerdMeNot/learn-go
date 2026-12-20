package main

import (
	"fmt"
	"time"
)

func main() {
	never := make(chan int) // nothing will ever send on this
	fmt.Println("waiting on a channel nobody sends on, and a 2s timer")
	select {
	case <-never:
	case <-time.After(2 * time.Second):
		fmt.Println("the timer fired; no deadlock was reported while it was pending")
	}
}
