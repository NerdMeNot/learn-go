package main

import (
	"fmt"
	"slices"
)

func main() {
	words := []string{"banana", "fig", "pear"}
	slices.SortFunc(words, func(a, b string) int {
		return len(a) - len(b) // negative means a goes first
	})
	fmt.Println(words)
}
