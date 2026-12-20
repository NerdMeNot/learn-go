package main

import "fmt"

// A Go array is a value: the function gets its own copy.
func zeroFirst(a [3]int) {
	a[0] = 0
}

func main() {
	a := [3]int{1, 2, 3}
	zeroFirst(a)
	fmt.Println("a =", a)

	// A slice is a window onto an array, and append writes into that array
	// when it has room: here it overwrites nums[2].
	nums := []int{1, 2, 3, 4}
	head := nums[:2]
	head = append(head, 99)
	fmt.Println("head =", head)
	fmt.Println("nums =", nums)
}
