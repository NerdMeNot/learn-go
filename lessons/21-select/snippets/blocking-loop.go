package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{})
	go func() {
		time.Sleep(50 * time.Millisecond)
		close(done)
	}()

	passes := 0
	for {
		passes++
		select { // no default: the goroutine sleeps until done is closed
		case <-done:
			fmt.Println("done after", passes, "pass round the loop")
			return
		}
	}
}
