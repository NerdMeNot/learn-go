// The Go way: copy when you want a separate slice.
package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3}
	b := slices.Clone(a[:2])
	b = append(b, 99)
	fmt.Println("a:", a)
	fmt.Println("b:", b)
}
