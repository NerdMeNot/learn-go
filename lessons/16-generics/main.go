package main

import (
	"cmp"
	"fmt"
)

// Largest works for any ordered type: ints, floats, strings.
func Largest[T cmp.Ordered](xs []T) T {
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best
}

// Stack is a generic type: Stack[int], Stack[string], and so on.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }

// Pop returns the top item, and false if the stack was empty.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	x := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return x, true
}

func main() {
	fmt.Println("largest int:", Largest([]int{3, 9, 4}))
	fmt.Println("largest string:", Largest([]string{"pear", "apple", "fig"}))

	var s Stack[string]
	s.Push("a")
	s.Push("b")
	top, ok := s.Pop()
	fmt.Println("pop:", top, ok)
	s.Pop()
	top, ok = s.Pop()
	fmt.Printf("pop on empty: %q %v\n", top, ok)
}
