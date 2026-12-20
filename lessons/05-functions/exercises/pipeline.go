package funcs

// Pipeline applies each function in steps, in order, to every number in nums
// and returns the results in a new slice. nums itself must not change. With
// no steps, the result is a copy of nums.
func Pipeline(nums []int, steps ...func(int) int) []int {
	panic("TODO: make a new slice of len(nums); for each number, run it through every step")
}
