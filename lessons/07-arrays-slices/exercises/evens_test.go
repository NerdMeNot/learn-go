package slicing

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestEvens(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3, 4}, []int{2, 4}},
		{[]int{-2, 0, 7}, []int{-2, 0}},
		{[]int{1, 3}, []int{}},
		{nil, []int{}},
	}
	for _, c := range cases {
		got := Evens(c.nums)
		if !slices.Equal(got, c.want) {
			t.Errorf("Evens(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}

func TestEvensJSON(t *testing.T) {
	b, _ := json.Marshal(Evens([]int{1, 3}))
	if string(b) != "[]" {
		t.Errorf("json.Marshal(Evens([]int{1, 3})) = %s, want [] (a nil slice gives null)", b)
	}
}
