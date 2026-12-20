package main

import "fmt"

type Server struct {
	events chan string // never made: nil
}

func main() {
	var s Server
	go func() { s.events <- "started" }() // a send on a nil channel waits forever
	fmt.Println(<-s.events)               // and so does a receive
}
