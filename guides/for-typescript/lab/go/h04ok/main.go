// The Go way: convert between struct types with the same fields, or ask for
// behaviour with an interface, which is structural.
package main

import (
	"fmt"
	"math"
)

type Point struct{ X, Y float64 }
type Vec struct{ X, Y float64 }

func (v Vec) Len() float64 { return math.Hypot(v.X, v.Y) }

func dist(p Point) float64 { return math.Hypot(p.X, p.Y) }

type Lengther interface{ Len() float64 }

func show(l Lengther) { fmt.Println("length", l.Len()) }

func main() {
	v := Vec{3, 4}
	fmt.Println(dist(Point(v)))
	show(v)
}
