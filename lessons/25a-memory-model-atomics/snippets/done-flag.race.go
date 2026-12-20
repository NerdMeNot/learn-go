package main

import "fmt"

var message string
var done bool

func setup() {
	message = "hello, world"
	done = true
}

func main() {
	go setup()
	for !done { // wait until setup says it has finished
	}
	fmt.Println(message)
}
