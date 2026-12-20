package main

import (
	"fmt"
	"iter"
	"slices"
)

// Fib returns an iterator over the Fibonacci numbers. It never ends by itself:
// it stops when the loop stops asking (yield returns false).
func Fib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func main() {
	var small []int
	for n := range Fib() {
		if n > 50 {
			break
		}
		small = append(small, n)
	}
	fmt.Println("under 50:", small)

	steps := []string{"mix", "bake", "eat"}
	for i, s := range slices.Backward(steps) {
		fmt.Println("undo", i, s)
	}
}
