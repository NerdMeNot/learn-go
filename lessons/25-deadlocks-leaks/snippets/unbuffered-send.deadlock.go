package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 42 // waits for a receiver; there is none
	fmt.Println("received:", <-ch)
}
