package main

import "fmt"

type List[T any] []T

// T is constrained by any (from the type), so + is not allowed.
func (l List[T]) Sum() T {
	var total T
	for _, x := range l {
		total += x
	}
	return total
}

// Nor is ==. A method cannot add a constraint to the type's own T.
func (l List[T]) Contains(v T) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(List[int]{1, 2, 3}.Sum(), List[int]{1, 2}.Contains(2))
}
