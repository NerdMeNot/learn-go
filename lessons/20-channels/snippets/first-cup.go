package main

import (
	"fmt"
	"time"
)

// brew makes one coffee and puts it into the channel.
func brew(cups chan string) {
	time.Sleep(time.Second) // grinding, steaming, pouring
	cups <- "latte"
}

func main() {
	cups := make(chan string) // a channel that carries strings
	go brew(cups)

	fmt.Println("waiting at the counter")
	cup := <-cups // stops here until there is something to take
	fmt.Println("got a", cup)
}
