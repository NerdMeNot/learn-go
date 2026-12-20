package dispatch

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

// TotalSquares is written for one concrete type.
func TotalSquares(xs []Square) float64 {
	t := 0.0
	for _, x := range xs {
		t += x.Area()
	}
	return t
}

// TotalIface takes interface values: each Area call is a dynamic call.
func TotalIface(xs []Shape) float64 {
	t := 0.0
	for _, x := range xs {
		t += x.Area()
	}
	return t
}

// TotalGeneric takes a slice of one type S that has Area.
func TotalGeneric[S Shape](xs []S) float64 {
	t := 0.0
	for _, x := range xs {
		t += x.Area()
	}
	return t
}

// Sum uses an operator, not a method.
func Sum[T ~float64](xs []T) T {
	var t T
	for _, x := range xs {
		t += x
	}
	return t
}

func SumFloats(xs []float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t
}
