package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type Invoice struct {
	ID     string
	Amount int
	Paid   bool
}

func (i Invoice) IsPaid() bool { return i.Paid }

func (i Invoice) Compare(other Invoice) int { return cmp.Compare(i.Amount, other.Amount) }

type List[T any] []T

func (l List[T]) Len() int { return len(l) }

func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }

func main() {
	// Method expressions: the receiver becomes the first parameter.
	fmt.Printf("Invoice.IsPaid:  %T\n", Invoice.IsPaid)
	fmt.Printf("Invoice.Compare: %T\n", Invoice.Compare)

	invs := []Invoice{{"INV-1", 120, true}, {"INV-2", 80, false}, {"INV-3", 230, true}}
	slices.SortFunc(invs, Invoice.Compare)            // a func(a, b Invoice) int
	unpaid := slices.DeleteFunc(invs, Invoice.IsPaid) // a func(Invoice) bool
	fmt.Println("unpaid:", unpaid)

	// On a generic type, name the instantiation: List[int], not List.
	length := List[int].Len
	fmt.Printf("List[int].Len:   %T = %d\n", length, length(List[int]{1, 2, 3}))
	push := (*Stack[string]).Push
	fmt.Printf("(*Stack[string]).Push: %T\n", push)

	// A generic method needs its own type argument too.
	toText := List[int].Map[string]
	fmt.Printf("List[int].Map[string]: %T\n", toText)
	fmt.Println("result:", toText(List[int]{1, 2}, strconv.Itoa))

	// A method value binds the receiver; the type argument is still needed.
	l := List[int]{3, 4}
	double := l.Map[int]
	fmt.Printf("l.Map[int]: %T = %v\n", double, double(func(x int) int { return 2 * x }))
}
