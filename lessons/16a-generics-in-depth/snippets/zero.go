package main

import "fmt"

// IsZero compares with the zero value, so T must be comparable.
func IsZero[T comparable](v T) bool {
	var zero T
	return v == zero
}

// FirstOr returns the zero value of T for an empty slice. *new(T) is the
// same value as var zero T, written as an expression.
func FirstOr[T any](xs []T) T {
	if len(xs) == 0 {
		return *new(T)
	}
	return xs[0]
}

func main() {
	var err error
	fmt.Println("IsZero:", IsZero(0), IsZero("x"), IsZero[*int](nil), IsZero(err))
	fmt.Printf("FirstOr: %q %v %v\n", FirstOr([]string{}), FirstOr([]int(nil)), FirstOr([][]int{}) == nil)
}
