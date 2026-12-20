package main

import "fmt"

func double(nums ...int) []int {
	out := make([]int, len(nums))
	for i, n := range nums {
		out[i] = n * 2
	}
	return out
}

func main() {
	scores := []int{10, 20, 30}
	fmt.Println("doubled:", double(scores...))
	fmt.Println("scores: ", scores)
}
