// A worker that ranges over a ticker's channel, and someone who stops the ticker.
package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(100 * time.Millisecond)
	returned := make(chan struct{})

	go func() {
		defer close(returned)
		for range ticker.C {
			fmt.Println("tick")
		}
	}()

	time.Sleep(350 * time.Millisecond)
	ticker.Stop()
	fmt.Println("ticker stopped")

	select {
	case <-returned:
		fmt.Println("the worker returned")
	case <-time.After(time.Second):
		fmt.Println("one second later, the worker is still waiting for a tick")
	}
}
