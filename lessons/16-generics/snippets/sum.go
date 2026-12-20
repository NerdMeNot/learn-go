package main

import "fmt"

// Number is our own constraint: an int or a float64.
type Number interface {
	int | float64
}

func Sum[T Number](xs []T) T {
	var total T // starts at T's zero value
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println("points:", Sum([]int{30, 90, 40}))
	fmt.Println("hours:", Sum([]float64{1.5, 2.25}))
}
