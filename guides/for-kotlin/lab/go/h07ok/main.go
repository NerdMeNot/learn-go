// The Go way: a method in the interface, so every shape must have it to compile.
package main

import "fmt"

type Shape interface{ Area() float64 }

type Circle struct{ R float64 }
type Square struct{ Side float64 }
type Triangle struct{ Base, Height float64 }

func (c Circle) Area() float64   { return 3 * c.R * c.R }
func (s Square) Area() float64   { return s.Side * s.Side }
func (t Triangle) Area() float64 { return t.Base * t.Height / 2 }

func main() {
	for _, s := range []Shape{Circle{1}, Square{2}, Triangle{4, 3}} {
		fmt.Printf("%T %v\n", s, s.Area())
	}
}
