package main

import (
	"fmt"
	"slices"
)

// Dedupe returns names without repeats.
func Dedupe(names []string) []string {
	slices.Sort(names)
	return slices.Compact(names)
}

func main() {
	names := []string{"mia", "li", "mia", "ana", "li"}
	fmt.Println(Dedupe(names))
	fmt.Println(names)
}
