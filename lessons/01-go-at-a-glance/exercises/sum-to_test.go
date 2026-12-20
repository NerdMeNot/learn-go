package sum

import "testing"

func TestSumTo(t *testing.T) {
	cases := []struct{ n, want int }{
		{4, 10},
		{1, 1},
		{100, 5050},
		{0, 0},
		{-3, 0},
	}
	for _, c := range cases {
		if got := SumTo(c.n); got != c.want {
			t.Errorf("SumTo(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}
