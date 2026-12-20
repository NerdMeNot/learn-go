package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.NewTimer(10 * time.Millisecond)
	time.Sleep(50 * time.Millisecond) // the timer fires; nobody receives yet
	fmt.Println("Stop:", t.Stop())
	select {
	case <-t.C:
		fmt.Println("received a stale value")
	default:
		fmt.Println("nothing to receive")
	}
}
