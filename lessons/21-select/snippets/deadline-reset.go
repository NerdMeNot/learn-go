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
	got := 0
	for {
		select {
		case _, ok := <-in:
			if !ok {
				fmt.Println("read all", got, "updates; the limit never fired")
				return
			}
			got++
		case <-time.After(250 * time.Millisecond): // meant: 250ms for the whole loop
			fmt.Println("gave up after", got, "updates")
			return
		}
	}
}
