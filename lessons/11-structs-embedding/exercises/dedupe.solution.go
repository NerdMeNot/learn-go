package points

type Point struct {
	X, Y int
}

// Dedupe returns the points with repeats removed, keeping the first of each
// in its original order. It never returns nil.
func Dedupe(points []Point) []Point {
	seen := map[Point]bool{}
	out := []Point{}
	for _, p := range points {
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}
