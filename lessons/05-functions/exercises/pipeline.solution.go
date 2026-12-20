package funcs

// Pipeline applies each function in steps, in order, to every number in nums
// and returns the results in a new slice. nums itself must not change. With
// no steps, the result is a copy of nums.
func Pipeline(nums []int, steps ...func(int) int) []int {
	out := make([]int, len(nums))
	for i, n := range nums {
		for _, step := range steps {
			n = step(n)
		}
		out[i] = n
	}
	return out
}
