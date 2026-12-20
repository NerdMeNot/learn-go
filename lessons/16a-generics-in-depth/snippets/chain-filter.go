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

func main() {
	all := List[Invoice]{{"A1", 120, true}, {"A2", 80, false}, {"A3", 230, false}}
	unpaid := all.Filter(func(i Invoice) bool { return !i.Paid })
	fmt.Println(unpaid)
}
