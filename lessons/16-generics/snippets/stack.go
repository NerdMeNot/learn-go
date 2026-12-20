package main

import "fmt"

// Stack holds values of one type, and gives back the newest first.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }

// Pop takes the newest item off. It says false if there is nothing.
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
	var pages Stack[string]
	pages.Push("home")
	pages.Push("cart")
	fmt.Println(pages.Pop())
	fmt.Println(pages.Pop())
	fmt.Println(pages.Pop())
}
