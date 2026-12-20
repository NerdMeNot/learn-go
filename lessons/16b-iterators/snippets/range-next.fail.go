package main

import (
	"fmt"
	"iter"
	"slices"
)

func main() {
	next, stop := iter.Pull(slices.Values([]int{1, 2, 3}))
	defer stop()
	for v := range next { // next is a pull function, not an iterator
		fmt.Println(v)
	}
}
