package main

import "fmt"

// List is a slice with methods. Map and Fold have type parameters of their own
// (U and A), which methods may declare since Go 1.27.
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

func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

func (l List[T]) Fold[A any](init A, f func(A, T) A) A {
	acc := init
	for _, x := range l {
		acc = f(acc, x)
	}
	return acc
}

type Invoice struct {
	ID     string
	Amount int
	Paid   bool
}

func (i Invoice) IsPaid() bool { return i.Paid }

func main() {
	invoices := List[Invoice]{
		{"INV-1", 120, true},
		{"INV-2", 80, false},
		{"INV-3", 230, true},
	}

	// Invoice.IsPaid is a method expression: a func(Invoice) bool.
	paid := invoices.Filter(Invoice.IsPaid).
		Map(func(i Invoice) int { return i.Amount }).
		Fold(0, func(sum, n int) int { return sum + n })
	fmt.Println("paid total:", paid)

	ids := invoices.Map(func(i Invoice) string { return i.ID })
	fmt.Printf("ids: %v (%T)\n", ids, ids)
}
