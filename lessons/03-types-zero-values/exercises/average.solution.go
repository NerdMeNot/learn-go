package average

// Average returns the mean of nums as a float64: Average([]int{1, 2}) is 1.5, not 1.
// The average of no numbers is 0 (not NaN).
func Average(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return float64(sum) / float64(len(nums))
}
