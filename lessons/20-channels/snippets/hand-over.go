package main

import (
	"fmt"
	"time"
)

func brew(cups chan string) {
	fmt.Println("barista: it's ready, holding it out")
	cups <- "latte"
	fmt.Println("barista: you took it")
}

func main() {
	cups := make(chan string) // no size: the channel has no room inside
	go brew(cups)

	time.Sleep(time.Second) // you're still across the room
	fmt.Println("you: walking up")
	cup := <-cups
	time.Sleep(time.Second)
	fmt.Println("you: drinking the", cup)
}
