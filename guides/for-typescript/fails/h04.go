// The TypeScript habit: a value fits a type if it has the right shape.
package main

import (
	"fmt"
	"math"
)

type Point struct{ X, Y float64 }
type Vec struct{ X, Y float64 }

func dist(p Point) float64 { return math.Hypot(p.X, p.Y) }

func main() {
	v := Vec{3, 4}
	fmt.Println(dist(v))
}
