package main

import "fmt"

func finish(done chan struct{}) {
	close(done)
}

func main() {
	done := make(chan struct{})
	finish(done)
	fmt.Println("finished once")
	finish(done) // a second close of the same channel
	fmt.Println("not reached")
}
