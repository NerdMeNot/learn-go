package escape

type Point struct{ X, Y int }

// NewPoint returns a pointer to a new Point.
func NewPoint(x, y int) *Point { return &Point{x, y} }
