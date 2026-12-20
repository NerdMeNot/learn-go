package where

type Point struct{ X, Y int }

// Sum makes a Point with new, uses it, and lets nothing out.
func Sum(x, y int) int {
	p := new(Point)
	p.X, p.Y = x, y
	return p.X + p.Y
}

// Counter declares a plain variable and returns its address.
func Counter() *int {
	var n int
	return &n
}
