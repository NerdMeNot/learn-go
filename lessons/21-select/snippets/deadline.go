package main

import (
	"fmt"
	"time"
)

// updates sends six messages, one every 100ms, then closes.
func updates() <-chan string {
	ch := make(chan string)
	go func() {
		for range 6 {
			time.Sleep(100 * time.Millisecond)
			ch <- "nearly there"
		}
		close(ch)
	}()
	return ch
}

func main() {
	in := updates()
	limit := time.After(250 * time.Millisecond) // one timer, made before the loop
	got := 0
	for {
		select {
		case _, ok := <-in:
			if !ok {
				fmt.Println("read all", got, "updates")
				return
			}
			got++
		case <-limit:
			fmt.Println("gave up after", got, "updates")
			return
		}
	}
}
