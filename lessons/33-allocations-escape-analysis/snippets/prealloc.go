package main

import (
	"fmt"
	"testing"
)

var n = 1000

func grow() []int {
	var s []int
	for i := range n {
		s = append(s, i)
	}
	return s
}

func reserve() []int {
	s := make([]int, 0, n) // the length you'll reach, known up front
	for i := range n {
		s = append(s, i)
	}
	return s
}

func main() {
	fmt.Println("append 1000 ints, allocations:")
	fmt.Println("  from a nil slice: ", testing.AllocsPerRun(100, func() { grow() }))
	fmt.Println("  make(..., 0, n):  ", testing.AllocsPerRun(100, func() { reserve() }))
}
