package main

import "fmt"

// Number is a constraint: an interface that lists the types allowed.
// ~float64 means "float64, or any type whose underlying type is float64".
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T // the zero value of T: 0 for every type in Number
	for _, x := range xs {
		total += x
	}
	return total
}

type Celsius float64

func main() {
	fmt.Println("ints:", Sum([]int{1, 2, 3}))
	fmt.Println("floats:", Sum([]float64{0.5, 0.25}))
	fmt.Println("celsius:", Sum([]Celsius{20.5, 1.5}))
	fmt.Println("empty:", Sum([]int{}))
}
