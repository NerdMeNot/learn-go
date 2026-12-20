package main

import (
	"fmt"
	"slices"
)

// To change the caller's data, take a slice (or a pointer to the array).
func zeroFirst(a []int) {
	a[0] = 0
}

func main() {
	a := [3]int{1, 2, 3}
	zeroFirst(a[:])
	fmt.Println("a =", a)

	// For a head you can append to safely, cap it (the third index sets its
	// capacity, so append must copy) or clone it.
	nums := []int{1, 2, 3, 4}
	head := nums[:2:2]
	head = append(head, 99)
	other := slices.Clone(nums[:2])
	other = append(other, 77)
	fmt.Println("head =", head, "other =", other)
	fmt.Println("nums =", nums)
}
