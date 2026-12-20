package dispatch

import "testing"

const n = 10_000

var (
	squares  = make([]Square, n)
	pointers = make([]*Square, n)
	ifaces   = make([]Shape, n) // each holds a copy of a Square
	ifacePtr = make([]Shape, n) // each holds a *Square into squares
	floats   = make([]float64, n)
	sink     float64
)

func init() {
	for i := range n {
		squares[i] = Square{float64(i)}
		pointers[i] = &squares[i]
		ifaces[i] = squares[i]
		ifacePtr[i] = &squares[i]
		floats[i] = float64(i)
	}
}

func BenchmarkMethodConcrete(b *testing.B) {
	for b.Loop() {
		sink = TotalSquares(squares)
	}
}

func BenchmarkMethodGenericValues(b *testing.B) {
	for b.Loop() {
		sink = TotalGeneric(squares)
	}
}

func BenchmarkMethodGenericPointers(b *testing.B) {
	for b.Loop() {
		sink = TotalGeneric(pointers)
	}
}

func BenchmarkMethodInterfaceValues(b *testing.B) {
	for b.Loop() {
		sink = TotalIface(ifaces)
	}
}

func BenchmarkMethodInterfacePointers(b *testing.B) {
	for b.Loop() {
		sink = TotalIface(ifacePtr)
	}
}

func BenchmarkOperatorConcrete(b *testing.B) {
	for b.Loop() {
		sink = SumFloats(floats)
	}
}

func BenchmarkOperatorGeneric(b *testing.B) {
	for b.Loop() {
		sink = Sum(floats)
	}
}
