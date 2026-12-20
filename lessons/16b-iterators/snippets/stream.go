package main

import (
	"fmt"
	"iter"
	"slices"
)

// Stream is an iter.Seq with methods, so calls chain left to right.
type Stream[T any] iter.Seq[T]

func (s Stream[T]) Filter(keep func(T) bool) Stream[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Map has its own type parameter, U: a generic method, new in Go 1.27.
func (s Stream[T]) Map[U any](f func(T) U) Stream[U] {
	return func(yield func(U) bool) {
		for v := range s {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func (s Stream[T]) Take(n int) Stream[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		seen := 0
		for v := range s {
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

func Naturals(yield func(int) bool) {
	for n := 1; ; n++ {
		if !yield(n) {
			return
		}
	}
}

func main() {
	labels := Stream[int](Naturals).
		Filter(func(n int) bool { return n%2 == 1 }).
		Map(func(n int) string { return fmt.Sprintf("#%d", n*n) }).
		Take(3)

	for l := range labels { // a Stream ranges like any Seq
		fmt.Println(l)
	}
	fmt.Println(slices.Collect(iter.Seq[string](labels))) // convert to pass it on
}
