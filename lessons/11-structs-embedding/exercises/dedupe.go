package points

type Point struct {
	X, Y int
}

// Dedupe returns the points with repeats removed, keeping the first of each
// in its original order. It never returns nil.
func Dedupe(points []Point) []Point {
	panic("TODO: a map[Point]bool remembers which points you have seen")
}
