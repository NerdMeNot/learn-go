package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }

func main() {
	push := Stack[int].Push // Push is on *Stack[int], not Stack[int]
	fmt.Println(push)
}
