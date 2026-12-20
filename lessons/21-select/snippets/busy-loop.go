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

	spins := 0
	for {
		select {
		case <-done:
			fmt.Println("done after", spins, "passes round the loop")
			return
		default: // nothing ready, so go straight round again
			spins++
		}
	}
}
