// TODO: every comment below is in the wrong form for go doc. Rewrite each so
// that it starts with the name it documents (and the package comment with
// "Package shapes"). The code itself is fine.

// shapes has helpers for circles.
package shapes

import "math"

// The circle constant, to the precision of a float64.
const Pi = math.Pi

// A circle.
type Circle struct {
	Radius float64
}

// Makes a circle with radius r.
func NewCircle(r float64) Circle { return Circle{Radius: r} }

// Returns the area.
func (c Circle) Area() float64 { return Pi * c.Radius * c.Radius }
