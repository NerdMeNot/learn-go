package main

import (
	"fmt"
	"slices"
)

func reset(xs []int) []int {
	xs = slices.Clone(xs) // work on a copy, and return it
	xs[0] = 0
	return xs
}

func main() {
	a := []int{1, 2, 3}
	b := slices.Clone(a)
	b[0] = 99
	fmt.Println(a, b)

	c := reset(a)
	fmt.Println(a, c)

	arr := [3]int{1, 2, 3} // an array, unlike a slice, is a value: = copies it
	arr2 := arr
	arr2[0] = 99
	fmt.Println(arr, arr2)
}
