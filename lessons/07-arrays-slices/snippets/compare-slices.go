package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}
	fmt.Println("slices.Equal:", slices.Equal(a, b))
	fmt.Println("a == nil:", a == nil) // the one comparison == allows
}
