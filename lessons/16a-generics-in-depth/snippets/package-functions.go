package main

import (
	"fmt"
	"strings"
)

type List[T any] []T

func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

// Then passes the list to any function that takes and returns a List[T],
// so a package function can sit in the middle of a chain.
func (l List[T]) Then(f func(List[T]) List[T]) List[T] { return f(l) }

type Number interface {
	~int | ~int64 | ~float64
}

// Sum needs + on T, so it is a package function with its own constraint.
func Sum[T Number](l List[T]) T {
	var total T
	for _, x := range l {
		total += x
	}
	return total
}

// Distinct needs == on T.
func Distinct[T comparable](l List[T]) List[T] {
	seen := map[T]bool{}
	var out List[T]
	for _, x := range l {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func main() {
	words := List[string]{"Go", "go", "GO", "Rust"}
	fmt.Println("distinct:", words.Map(strings.ToLower).Then(Distinct))
	fmt.Println("sum:", Sum(words.Map(func(w string) int { return len(w) })))
}
