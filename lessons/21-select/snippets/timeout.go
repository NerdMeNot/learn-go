package main

import (
	"fmt"
	"time"
)

// ask texts a friend, who replies after a while.
func ask(takes time.Duration) <-chan string {
	ch := make(chan string)
	go func() {
		time.Sleep(takes)
		ch <- "on my way"
	}()
	return ch
}

func wait(takes time.Duration) {
	select {
	case msg := <-ask(takes):
		fmt.Println(msg)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("no reply, taking the bus")
	}
}

func main() {
	wait(10 * time.Millisecond) // a quick friend
	wait(time.Second)           // a slow one
}
