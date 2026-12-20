package main

import "fmt"

func reset(xs []int) {
	xs[0] = 0
}

func main() {
	a := []int{1, 2, 3}
	b := a // copies the slice header, not the elements
	b[0] = 99
	fmt.Println(a, b)

	reset(a) // the function gets the same elements too
	fmt.Println(a)
}
