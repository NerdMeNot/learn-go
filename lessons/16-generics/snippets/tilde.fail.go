package main

import "fmt"

// No ~: exactly int or float64, nothing else.
type Number interface {
	int | float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

type Celsius float64

func main() {
	fmt.Println(Sum([]Celsius{20.5, 1.5}))
}
