package walk

import (
	"math/rand/v2"
	"testing"
)

const n = 1 << 20

func BenchmarkSum(b *testing.B) {
	values := make([]Parcel, n)
	inOrder := make([]*Parcel, n)
	for i := range inOrder {
		inOrder[i] = &Parcel{Weight: int64(i)}
	}
	shuffled := append([]*Parcel(nil), inOrder...)
	rand.New(rand.NewPCG(1, 2)).Shuffle(n, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	b.Run("values", func(b *testing.B) {
		for b.Loop() {
			SumValues(values)
		}
	})
	b.Run("pointers-in-order", func(b *testing.B) {
		for b.Loop() {
			SumPointers(inOrder)
		}
	})
	b.Run("pointers-shuffled", func(b *testing.B) {
		for b.Loop() {
			SumPointers(shuffled)
		}
	})
}
