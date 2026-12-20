package average

import "testing"

func TestAverage(t *testing.T) {
	cases := []struct {
		nums []int
		want float64
	}{
		{[]int{1, 2}, 1.5},
		{[]int{2, 4, 6}, 4},
		{[]int{-1, 0}, -0.5},
		{nil, 0},
	}
	for _, c := range cases {
		if got := Average(c.nums); got != c.want {
			t.Errorf("Average(%v) = %v; want %v", c.nums, got, c.want)
		}
	}
}
