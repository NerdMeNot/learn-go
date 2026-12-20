package main

import "fmt"

func main() {
	counter := make(chan string, 3) // room for 3 cups

	counter <- "latte" // nobody is taking yet, and that's fine
	counter <- "mocha"
	counter <- "chai"
	fmt.Println("cups waiting:", len(counter), "of", cap(counter))

	fmt.Println("took:", <-counter) // the oldest comes out first
	fmt.Println("took:", <-counter)
	fmt.Println("cups waiting:", len(counter))
}
