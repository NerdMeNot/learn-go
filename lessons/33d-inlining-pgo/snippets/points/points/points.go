package points

type Point struct{ X, Y int }

func NewPoint(x, y int) *Point { return &Point{x, y} }

//go:noinline
func NewPointCalled(x, y int) *Point { return &Point{x, y} }

func Sum() int {
	p := NewPoint(1, 2)
	q := NewPointCalled(3, 4)
	return p.X + p.Y + q.X + q.Y
}
