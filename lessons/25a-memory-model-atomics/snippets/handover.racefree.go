package main

import "fmt"

var message string

func main() {
	ready := make(chan bool)
	go func() {
		message = "hello, world" // 1. write
		ready <- true            // 2. send
	}()
	<-ready              // 3. receive
	fmt.Println(message) // 4. read
}
