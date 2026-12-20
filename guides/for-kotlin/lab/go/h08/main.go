// The Kotlin habit: a List parameter is read-only, so the caller's list is safe.
package main

import "fmt"

func normalise(xs []int) []int {
	for i, x := range xs {
		if x < 0 {
			xs[i] = 0
		}
	}
	return xs
}

func main() {
	scores := []int{5, -2, 7}
	clean := normalise(scores)
	fmt.Println("clean: ", clean)
	fmt.Println("scores:", scores)
}
