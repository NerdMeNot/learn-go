package main

import "fmt"

func main() {
	nums := make([]int, 1, 1) // room for exactly one element
	p := &nums[0]

	nums = append(nums, 2) // no room: append copies to a new array
	*p = 100               // writes the old array

	fmt.Println("nums:", nums, " *p:", *p)
}
