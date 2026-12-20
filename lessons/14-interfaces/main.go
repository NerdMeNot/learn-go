package main

import (
	"fmt"
	"math"
)

// Shape is satisfied by any type with an Area() float64 method.
type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

// Neither type says "implements Shape": having the method is enough.
func (r Rect) Area() float64   { return r.W * r.H }
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

func total(shapes []Shape) float64 {
	sum := 0.0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func main() {
	shapes := []Shape{Rect{W: 3, H: 4}, Circle{R: 1}}
	for _, s := range shapes {
		fmt.Printf("area: %.2f\n", s.Area())
	}
	fmt.Printf("total: %.2f\n", total(shapes))
}
