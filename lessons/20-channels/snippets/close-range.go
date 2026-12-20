package main

import "fmt"

func barista(cups chan string) {
	for _, drink := range []string{"latte", "mocha", "chai"} {
		cups <- drink
	}
	close(cups) // "that was the last one"
}

func main() {
	cups := make(chan string)
	go barista(cups)

	for cup := range cups {
		fmt.Println("got a", cup)
	}
	fmt.Println("no more coming")
}
