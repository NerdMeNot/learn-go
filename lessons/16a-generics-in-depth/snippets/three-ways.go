package main

import (
	"fmt"
	"math"
	"slices"
)

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }
type Circle struct{ R float64 }

func (s Square) Area() float64 { return s.Side * s.Side }
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// 1. An interface: any mix of shapes, one dynamic call per item.
func TotalArea(shapes []Shape) float64 {
	t := 0.0
	for _, s := range shapes {
		t += s.Area()
	}
	return t
}

// 2. A type parameter: one shape type per call, and the caller's slice as is.
func TotalAreaOf[S Shape](shapes []S) float64 {
	t := 0.0
	for _, s := range shapes {
		t += s.Area()
	}
	return t
}

// 3. any: everything builds, and the checks move to the run.
func ContainsAny(xs []any, v any) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func main() {
	mixed := []Shape{Square{2}, Circle{1}}
	squares := []Square{{1}, {2}}

	fmt.Printf("interface, mixed:   %.2f\n", TotalArea(mixed))
	fmt.Printf("generic, []Square:  %.2f\n", TotalAreaOf(squares))
	fmt.Printf("generic, []Shape:   %.2f (S is the interface)\n", TotalAreaOf(mixed))
	// TotalArea(squares) would not build: a []Square is not a []Shape.

	ids := []any{1, 2, 3}
	var id int64 = 2
	fmt.Println("any, int64(2) in {1,2,3}:", ContainsAny(ids, id)) // int(2) != int64(2)
	fmt.Println("generic, 2 in {1,2,3}:   ", slices.Contains([]int{1, 2, 3}, 2))
}
