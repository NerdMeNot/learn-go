package main

import (
	"fmt"
	"strings"
)

// divmod returns two results: the quotient and the remainder.
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// sum takes any number of ints. Inside, nums is a slice ([]int).
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// counter returns a function that remembers count between calls.
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	q, r := divmod(17, 5)
	fmt.Println("17 / 5:", q, "remainder", r)

	fmt.Println("sum:", sum(1, 2, 3), sum())
	nums := []int{4, 5, 6}
	fmt.Println("sum of a slice:", sum(nums...))

	shout := strings.ToUpper // a function is a value
	fmt.Println("shout:", shout("go"))

	next := counter()
	next()
	next()
	fmt.Println("count:", next())
}
