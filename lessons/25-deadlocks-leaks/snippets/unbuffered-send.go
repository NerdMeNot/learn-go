package main

import "fmt"

func main() {
	ch := make(chan int, 1) // room for one value: the send does not wait
	ch <- 42
	fmt.Println("received:", <-ch)
}
