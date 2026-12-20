package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3}
	b := slices.Clone(a[:2]) // a new array of its own
	b = append(b, 99)
	fmt.Println(a, b)

	c := a[:2:2] // or cap the window, so append has to copy
	c = append(c, 77)
	fmt.Println(a, c)
}
