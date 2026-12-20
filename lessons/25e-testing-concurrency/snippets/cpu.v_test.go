package work

import (
	"slices"
	"testing"
)

func TestSquares(t *testing.T) {
	t.Log("GOMAXPROCS:", Procs())
	if got := Squares([]int{1, 2, 3}); !slices.Equal(got, []int{1, 4, 9}) {
		t.Fatalf("got %v", got)
	}
}
