package sum

import "testing"

func TestSum(t *testing.T) {
	nums := make([]int, 1000)
	want := 0
	for i := range nums {
		nums[i] = i + 1
		want += i + 1
	}
	for _, parts := range []int{1, 3, 4, 7, 1000} {
		if got := Sum(nums, parts); got != want {
			t.Errorf("Sum(1..1000, %d) = %d; want %d", parts, got, want)
		}
	}
}

func TestSumEdgeCases(t *testing.T) {
	cases := []struct {
		nums  []int
		parts int
		want  int
	}{
		{nil, 4, 0},               // no numbers at all
		{[]int{5, -2}, 10, 3},     // more parts than numbers
		{[]int{1, 2, 3}, 0, 6},    // zero parts: use one
		{[]int{1, 2, 3}, -1, 6},   // negative parts: use one
		{[]int{-5, -5, 10}, 2, 0}, // negative numbers
	}
	for _, c := range cases {
		if got := Sum(c.nums, c.parts); got != c.want {
			t.Errorf("Sum(%v, %d) = %d; want %d", c.nums, c.parts, got, c.want)
		}
	}
}
