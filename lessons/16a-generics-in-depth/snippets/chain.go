package main

import "fmt"

type Invoice struct {
	ID     string
	Amount int
	Paid   bool
}

type List[T any] []T

// Filter keeps the items that keep says yes to.
func (l List[T]) Filter(keep func(T) bool) List[T] {
	out := List[T]{}
	for _, x := range l {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Map has a blank of its own, U: the type it turns each item into.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := List[U]{}
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

// Fold squeezes the list into one value of type A, starting from init.
func (l List[T]) Fold[A any](init A, f func(A, T) A) A {
	total := init
	for _, x := range l {
		total = f(total, x)
	}
	return total
}

func main() {
	all := List[Invoice]{{"A1", 120, true}, {"A2", 80, false}, {"A3", 230, false}}

	unpaid := all.Filter(func(i Invoice) bool { return !i.Paid })
	amounts := unpaid.Map(func(i Invoice) int { return i.Amount })
	owed := amounts.Fold(0, func(sum, n int) int { return sum + n })

	fmt.Printf("%T\n", unpaid)
	fmt.Printf("%T %v\n", amounts, amounts)
	fmt.Println("still owed:", owed)
}
