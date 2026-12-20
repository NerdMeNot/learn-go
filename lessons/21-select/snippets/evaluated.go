package main

import "fmt"

func next(label string) int {
	fmt.Println("evaluated:", label)
	return 1
}

func main() {
	ready := make(chan int, 1)
	ready <- 7
	full := make(chan int) // no receiver: a send here cannot go ahead

	select {
	case full <- next("the value for full"): // never chosen, but its value is still computed
		fmt.Println("sent")
	case v := <-ready:
		fmt.Println("received", v)
	}
}
