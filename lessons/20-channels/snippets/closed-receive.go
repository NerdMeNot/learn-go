package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 7
	ch <- 0 // a real zero, sent on purpose
	close(ch)

	for range 4 {
		v, ok := <-ch // ok is false only once the channel is closed and empty
		fmt.Println("v:", v, "ok:", ok)
	}
}
