package slicing

// Evens returns the even numbers in nums, in order. With no even numbers it
// returns an empty slice, not nil, so that JSON shows [] rather than null.
func Evens(nums []int) []int {
	out := []int{}
	for _, n := range nums {
		if n%2 == 0 {
			out = append(out, n)
		}
	}
	return out
}
