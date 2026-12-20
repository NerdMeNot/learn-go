// An iterator that ignores what yield returns.
package main

import (
	"fmt"
	"iter"
	"slices"
)

func double(seq iter.Seq[int]) iter.Seq[int] {
	return func(yield func(int) bool) {
		for v := range seq {
			yield(v * 2) // should be: if !yield(v * 2) { return }
		}
	}
}

func main() {
	nums := slices.Values([]int{1, 2, 3})

	fmt.Println("collect:", slices.Collect(double(nums)))

	for v := range double(nums) {
		fmt.Println("got", v)
		break
	}
}
