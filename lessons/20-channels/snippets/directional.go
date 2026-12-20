package main

import "fmt"

// produce may only send on out.
func produce(n int, out chan<- int) {
	for i := range n {
		out <- i
	}
	close(out) // the sender closes
}

// sum may only receive from in.
func sum(in <-chan int) int {
	total := 0
	for v := range in {
		total += v
	}
	return total
}

func main() {
	ch := make(chan int) // bidirectional; converts to either direction
	go produce(5, ch)
	fmt.Println("sum:", sum(ch))
}
