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
	scores := []int{10, 20, 30}
	fmt.Println(sum(scores...))
}
