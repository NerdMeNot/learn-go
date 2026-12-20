package main

import (
	"fmt"
	"iter"
)

func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		seen := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			seen++
			if seen == n {
				return
			}
		}
	}
}

// Naturals never ends on its own: 1, 2, 3, ...
func Naturals(yield func(int) bool) {
	for n := 1; ; n++ {
		fmt.Println("  source:", n)
		if !yield(n) {
			return
		}
	}
}

func main() {
	squares := Take(Map(Filter(Naturals,
		func(n int) bool { return n%2 == 1 }),
		func(n int) int { return n * n }),
		3)
	fmt.Println("nothing has run yet")

	for sq := range squares {
		fmt.Println("got", sq)
	}
}
