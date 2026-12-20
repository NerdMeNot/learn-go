package main

import "fmt"

// A file may have several init functions. They run in the order they are
// written, after every package-level variable is set and before main.
func init() { fmt.Println("init 1") }

func init() { fmt.Println("init 2") }

var ready = announce()

func announce() bool {
	fmt.Println("var ready")
	return true
}

func main() {
	fmt.Println("main, ready:", ready)
}
