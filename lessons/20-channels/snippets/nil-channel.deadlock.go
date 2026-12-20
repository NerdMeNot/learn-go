package main

import "fmt"

type Server struct {
	requests chan string // never made: its zero value is nil
}

func main() {
	var s Server
	fmt.Println("requests is nil:", s.requests == nil)
	go func() {
		s.requests <- "GET /" // a send on a nil channel blocks forever
	}()
	fmt.Println(<-s.requests) // and so does a receive
}
