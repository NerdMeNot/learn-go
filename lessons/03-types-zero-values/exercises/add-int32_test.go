package checked

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	cases := []struct {
		a, b int32
		want int32
		ok   bool
	}{
		{2, 3, 5, true},
		{-7, 7, 0, true},
		{math.MaxInt32, 0, math.MaxInt32, true},
		{math.MaxInt32, 1, 0, false},
		{math.MinInt32, -1, 0, false},
		{math.MaxInt32, math.MaxInt32, 0, false},
	}
	for _, c := range cases {
		got, ok := Add(c.a, c.b)
		if got != c.want || ok != c.ok {
			t.Errorf("Add(%d, %d) = %d, %v; want %d, %v", c.a, c.b, got, ok, c.want, c.ok)
		}
	}
}
