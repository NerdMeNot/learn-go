// Package shapes has helpers for circles.
package shapes

import "math"

// Pi is the circle constant, to the precision of a float64.
const Pi = math.Pi

// A Circle is a round shape with a radius.
type Circle struct {
	Radius float64
}

// NewCircle returns a circle with radius r.
func NewCircle(r float64) Circle { return Circle{Radius: r} }

// Area returns the area of c.
func (c Circle) Area() float64 { return Pi * c.Radius * c.Radius }
