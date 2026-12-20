// The Kotlin habit: a sealed interface, and a when that must cover every case.
package main

import "fmt"

type Shape interface{ isShape() }

type Circle struct{ R float64 }
type Square struct{ Side float64 }
type Triangle struct{ Base, Height float64 }

func (Circle) isShape()   {}
func (Square) isShape()   {}
func (Triangle) isShape() {}

func area(s Shape) float64 {
	switch s := s.(type) {
	case Circle:
		return 3 * s.R * s.R
	case Square:
		return s.Side * s.Side
	}
	return 0
}

func main() {
	for _, s := range []Shape{Circle{1}, Square{2}, Triangle{4, 3}} {
		fmt.Printf("%T %v\n", s, area(s))
	}
}
