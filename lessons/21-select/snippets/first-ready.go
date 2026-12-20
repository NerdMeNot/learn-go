package main

import (
	"fmt"
	"time"
)

// reply is a friend who takes a while to text back.
func reply(name string, takes time.Duration) <-chan string {
	ch := make(chan string)
	go func() {
		time.Sleep(takes)
		ch <- name + " can drive"
	}()
	return ch
}

func main() {
	asha := reply("Asha", 200*time.Millisecond)
	ben := reply("Ben", 20*time.Millisecond)

	for range 2 {
		select {
		case msg := <-asha:
			fmt.Println(msg)
		case msg := <-ben:
			fmt.Println(msg)
		}
	}
}
