package main

import "fmt"

func double(nums ...int) {
	for i, n := range nums {
		nums[i] = n * 2
	}
}

func main() {
	scores := []int{10, 20, 30}
	double(scores...)
	fmt.Println(scores)
}
