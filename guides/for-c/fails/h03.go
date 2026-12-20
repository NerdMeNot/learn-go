package main

import "fmt"

func main() {
	nums := [3]int{10, 20, 30}
	sum := 0
	// Walk the array with a pointer, as in C.
	for p := &nums[0]; p != &nums[2]; p++ {
		sum += *p
	}
	fmt.Println("sum =", sum)
}
