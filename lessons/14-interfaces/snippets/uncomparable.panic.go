package main

import "fmt"

func main() {
	a := any(1)
	b := any(1)
	fmt.Println("ints equal:", a == b)

	// == on two interfaces compiles, then compares the values inside.
	// Slices can't be compared, so this panics.
	a = []int{1}
	b = []int{1}
	fmt.Println("slices equal:", a == b)
}
