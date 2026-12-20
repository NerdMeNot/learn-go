package funcs

// MinMax returns the smallest and largest of nums. With no numbers there is
// no answer, so ok is false (and lo and hi are 0).
func MinMax(nums ...int) (lo, hi int, ok bool) {
	if len(nums) == 0 {
		return 0, 0, false
	}
	lo, hi = nums[0], nums[0]
	for _, n := range nums[1:] {
		lo = min(lo, n)
		hi = max(hi, n)
	}
	return lo, hi, true
}
