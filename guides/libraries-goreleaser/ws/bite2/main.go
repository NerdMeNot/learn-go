package main

import "fmt"

// Exported, because that is how the rest of the code wants to read it.
var Version = "dev"

func main() {
	fmt.Println("hello", Version)
}
