package main

import (
	"fmt"
	"sync"
)

func main() {
	toB := make(chan string)
	toA := make(chan string)
	var wg sync.WaitGroup
	wg.Go(func() { // A: waits to hear from B, then answers
		msg := <-toA
		toB <- "A got " + msg
	})
	wg.Go(func() { // B: also waits to hear from A first
		msg := <-toB
		toA <- "B got " + msg
	})
	wg.Wait()
	fmt.Println("done")
}
