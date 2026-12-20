package main

import (
	"fmt"
	"time"
)

func main() {
	in := make(chan string)
	go func() {
		for _, msg := range []string{"hello", "are you there?", "still here"} {
			time.Sleep(50 * time.Millisecond)
			in <- msg
		}
		// then silence
	}()

	idle := time.NewTimer(200 * time.Millisecond) // one timer, reused
	for {
		select {
		case msg := <-in:
			fmt.Println("message:", msg)
			idle.Reset(200 * time.Millisecond) // since Go 1.23, no need to drain idle.C first
		case <-idle.C:
			fmt.Println("idle for 200ms: closing the connection")
			return
		}
	}
}
