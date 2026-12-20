package main

import (
	"fmt"
	"iter"
	"slices"
)

type Stream[T any] iter.Seq[T]

func main() {
	s := Stream[int](slices.Values([]int{1, 2, 3}))
	fmt.Println(slices.Collect(s))
}
