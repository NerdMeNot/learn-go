package main

import (
	"fmt"
	"strings"
)

// produce sends each word on out, then closes out to say there are no more.
func produce(text string, out chan<- string) {
	for _, w := range strings.Fields(text) {
		out <- w // waits until main is ready to receive
	}
	close(out)
}

func main() {
	words := make(chan string) // an unbuffered channel of strings
	go produce("share memory by communicating", words)

	for w := range words { // receives until words is closed and empty
		fmt.Println("got:", w)
	}

	w, ok := <-words // a closed channel gives the zero value and ok == false
	fmt.Printf("after close: %q, ok=%v\n", w, ok)
}
