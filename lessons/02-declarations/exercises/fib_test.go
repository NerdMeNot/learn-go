package fib

import "testing"

func TestFib(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 55},
		{90, 2880067194370816120},
	}
	for _, c := range cases {
		if got := Fib(c.n); got != c.want {
			t.Errorf("Fib(%d) = %d; want %d", c.n, got, c.want)
		}
	}
}
