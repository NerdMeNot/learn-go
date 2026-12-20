package main

import (
	"cmp"
	"fmt"
)

// A generic function (Go 1.18 and later).
func Max[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		m = max(m, x)
	}
	return m
}

type List[T any] struct{ items []T }

func (l *List[T]) Push(x T) { l.items = append(l.items, x) }

// A generic method: a method with type parameters of its own (Go 1.27 and later).
func (l *List[T]) Map[U any](f func(T) U) []U {
	out := make([]U, 0, len(l.items))
	for _, x := range l.items {
		out = append(out, f(x))
	}
	return out
}

func main() {
	fmt.Println(Max([]int{3, 9, 4}), Max([]string{"pear", "apple"}))

	var l List[int]
	l.Push(1)
	l.Push(2)
	fmt.Println(l.Map(func(n int) string { return fmt.Sprint(n, "!") }))
}
