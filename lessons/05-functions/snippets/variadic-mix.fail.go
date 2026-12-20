package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	xs := []int{10, 20}
	fmt.Println(sum(1, xs...))
}
