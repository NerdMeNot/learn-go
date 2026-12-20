// Go 1.27's standard library has a uuid package. Same two experiments as the quick example.
package main

import (
	"fmt"
	"slices"
	"uuid"
)

func main() {
	var random, ordered []uuid.UUID
	for range 8 {
		random = append(random, uuid.New())
		ordered = append(ordered, uuid.NewV7())
	}

	fmt.Println("uuid.New():")
	for _, id := range random {
		fmt.Println("  ", id)
	}
	fmt.Println("  sorted as generated?", slices.IsSortedFunc(random, uuid.UUID.Compare))

	fmt.Println("\nuuid.NewV7():")
	for _, id := range ordered {
		fmt.Println("  ", id)
	}
	fmt.Println("  sorted as generated?", slices.IsSortedFunc(ordered, uuid.UUID.Compare))
}
