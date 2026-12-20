// The Go way: copy before changing when the caller's slice is not yours.
package main

import (
	"fmt"
	"slices"
)

func normalise(xs []int) []int {
	out := slices.Clone(xs)
	for i, x := range out {
		if x < 0 {
			out[i] = 0
		}
	}
	return out
}

func main() {
	scores := []int{5, -2, 7}
	clean := normalise(scores)
	fmt.Println("clean: ", clean)
	fmt.Println("scores:", scores)
}
