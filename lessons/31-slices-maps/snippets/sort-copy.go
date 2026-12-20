package main

import (
	"fmt"
	"slices"
)

func main() {
	signedUp := []string{"di", "bo", "ana"}

	byName := slices.Clone(signedUp) // a copy with its own array
	slices.Sort(byName)

	fmt.Println("by name:  ", byName)
	fmt.Println("signed up:", signedUp)
}
