package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type List[T any] []T

func (l List[T]) Filter(keep func(T) bool) List[T] {
	var out List[T]
	for _, x := range l {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Map's U is the method's own type parameter: a new one at every call.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

// SortedBy's K needs <, so its constraint is cmp.Ordered. T still needs nothing.
func (l List[T]) SortedBy[K cmp.Ordered](key func(T) K) List[T] {
	out := slices.Clone(l)
	slices.SortStableFunc(out, func(a, b T) int { return cmp.Compare(key(a), key(b)) })
	return out
}

func (l List[T]) Fold[A any](init A, f func(A, T) A) A {
	acc := init
	for _, x := range l {
		acc = f(acc, x)
	}
	return acc
}

func main() {
	words := List[string]{"generic", "go", "methods", "in", "release", "1.27"}

	long := words.Filter(func(w string) bool { return len(w) > 2 })
	byLen := long.SortedBy(func(w string) int { return len(w) })
	upper := byLen.Map(strings.ToUpper)
	lengths := upper.Map(func(w string) int { return len(w) })
	total := lengths.Fold(0, func(sum, n int) int { return sum + n })

	fmt.Printf("long:    %v %T\n", long, long)
	fmt.Printf("byLen:   %v %T\n", byLen, byLen)
	fmt.Printf("upper:   %v %T\n", upper, upper)
	fmt.Printf("lengths: %v %T\n", lengths, lengths)
	fmt.Printf("total:   %v %T\n", total, total)

	// The same steps, chained.
	fmt.Println("chained:", words.Filter(func(w string) bool { return len(w) > 2 }).
		SortedBy(func(w string) int { return len(w) }).
		Map(strings.ToUpper))
}
