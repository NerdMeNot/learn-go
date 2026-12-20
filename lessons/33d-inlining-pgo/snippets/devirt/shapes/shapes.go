package shapes

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return 3.14159 * c.R * c.R }

// Known: the compiler can see that s holds a Square.
func Known() float64 {
	var s Shape = Square{2}
	return s.Area()
}

// Total: shapes can hold anything, so each s.Area() is a call through the interface.
func Total(shapes []Shape) float64 {
	sum := 0.0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}
