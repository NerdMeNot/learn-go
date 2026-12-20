package main

import (
	"fmt"
	"time"
)

// fetch asks a mirror for a file; the answer arrives on the channel it returns.
func fetch(mirror string, delay time.Duration) <-chan string {
	ch := make(chan string, 1) // room for the answer, so a late sender never waits
	go func() {
		time.Sleep(delay)
		ch <- mirror
	}()
	return ch
}

func main() {
	a := fetch("mirror-a", 300*time.Millisecond)
	b := fetch("mirror-b", 30*time.Millisecond)

	select { // wait for whichever is ready first
	case m := <-a:
		fmt.Println("first answer:", m)
	case m := <-b:
		fmt.Println("first answer:", m)
	case <-time.After(150 * time.Millisecond):
		fmt.Println("no answer in 150ms")
	}

	c := fetch("mirror-c", 500*time.Millisecond)
	select {
	case m := <-c:
		fmt.Println("answer:", m)
	case <-time.After(150 * time.Millisecond):
		fmt.Println("mirror-c: no answer in 150ms")
	}
}
