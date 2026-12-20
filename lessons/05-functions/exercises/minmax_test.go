package funcs

import "testing"

func TestMinMax(t *testing.T) {
	cases := []struct {
		nums   []int
		lo, hi int
		ok     bool
	}{
		{[]int{3, 1, 4, 1, 5}, 1, 5, true},
		{[]int{7}, 7, 7, true},
		{[]int{-3, -8, -1}, -8, -1, true}, // starting at 0 would get these wrong
		{[]int{}, 0, 0, false},
		{nil, 0, 0, false},
	}
	for _, c := range cases {
		lo, hi, ok := MinMax(c.nums...)
		if lo != c.lo || hi != c.hi || ok != c.ok {
			t.Errorf("MinMax(%v...) = %d, %d, %v; want %d, %d, %v", c.nums, lo, hi, ok, c.lo, c.hi, c.ok)
		}
	}
}

func TestMinMaxArgs(t *testing.T) {
	if lo, hi, ok := MinMax(2, 9, 4); lo != 2 || hi != 9 || !ok {
		t.Errorf("MinMax(2, 9, 4) = %d, %d, %v; want 2, 9, true", lo, hi, ok)
	}
}
