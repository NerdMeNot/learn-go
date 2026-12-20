package main

import (
	"fmt"
	"regexp"
)

func main() {
	// Compile returns an error for a bad pattern...
	_, err := regexp.Compile(`[a-`)
	fmt.Println("Compile:", err)

	// ...MustCompile panics instead. Meant for patterns written in the source,
	// where a bad one is a bug in the program, not a problem with its input.
	re := regexp.MustCompile(`[a-`)
	fmt.Println(re)
}
