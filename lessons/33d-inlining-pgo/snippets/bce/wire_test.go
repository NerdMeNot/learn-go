package example

import (
	"example/wire"
	"testing"
)

func TestWire(t *testing.T) {
	b := []byte{1, 2, 0, 0}
	if wire.Uint32(b) != 513 || wire.Uint32Hint(b) != 513 {
		t.Error("Uint32 is wrong")
	}
	xs := []int{1, 2, 3}
	if wire.Sum(xs) != 6 || wire.SumFirst(xs, 2) != 3 || wire.SumFirstHint(xs, 2) != 3 {
		t.Error("Sum is wrong")
	}
}
