package main

import (
	"cmp"
	"fmt"
	"slices"
)

// The Go way: the constraint says what T must support. cmp.Ordered is every
// type that has < and >.
func MaxOf[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(MaxOf(3, 7))
	fmt.Println(MaxOf("pear", "apple"))
	// The standard library already has these: the built-in max, and slices.Max.
	fmt.Println(max(3, 7), slices.Max([]string{"pear", "apple"}))
}
