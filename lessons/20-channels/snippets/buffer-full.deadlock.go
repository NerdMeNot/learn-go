package main

import "fmt"

func main() {
	counter := make(chan string, 2)
	counter <- "latte"
	counter <- "mocha"
	fmt.Println("2 cups down, the counter is full")
	counter <- "chai" // no space, and nobody else to take a cup
	fmt.Println("not reached")
}
