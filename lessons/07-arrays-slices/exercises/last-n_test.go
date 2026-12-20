package slicing

import (
	"slices"
	"testing"
)

func TestLastN(t *testing.T) {
	cases := []struct {
		s    []int
		n    int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, []int{4, 5}},
		{[]int{1, 2, 3}, 3, []int{1, 2, 3}},
		{[]int{1, 2, 3}, 10, []int{1, 2, 3}},
		{[]int{1, 2, 3}, 0, []int{}},
		{[]int{1, 2, 3}, -1, []int{}},
		{nil, 2, []int{}},
	}
	for _, c := range cases {
		got := LastN(c.s, c.n)
		if !slices.Equal(got, c.want) {
			t.Errorf("LastN(%v, %d) = %v, want %v", c.s, c.n, got, c.want)
		}
	}
}
