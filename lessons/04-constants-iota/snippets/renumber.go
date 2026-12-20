package main

import "fmt"

// The old program.
const (
	oldActive = iota
	oldSuspended
)

// The new program, with Pending added in the middle.
const (
	newActive = iota
	newPending
	newSuspended
)

func main() {
	stored := oldSuspended // saved to a database by the old program
	fmt.Println("stored number:", stored)
	fmt.Println("new program reads it as Pending:", stored == newPending)
}
