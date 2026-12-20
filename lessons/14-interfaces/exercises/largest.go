package shapes

import "math"

type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

// Give Rect and Circle an Area method each, so they satisfy Shape.
func (r Rect) Area() float64 {
	panic("TODO: width times height")
}

func (c Circle) Area() float64 {
	_ = math.Pi
	panic("TODO: math.Pi times the radius squared")
}

// Largest returns the shape with the largest area, and true. With no
// shapes it returns nil, false.
func Largest(shapes []Shape) (Shape, bool) {
	panic("TODO: loop over shapes, keeping the one with the largest Area()")
}
