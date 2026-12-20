package sum

// Sum adds up nums using `parts` goroutines, each summing one contiguous part of
// the slice. With parts <= 0, use 1. With more parts than numbers, some parts
// are empty. Each goroutine writes its partial sum to its own element of a slice
// of partial sums; add those up after every goroutine has finished.
func Sum(nums []int, parts int) int {
	panic("TODO: split nums into parts, start a goroutine per part with a sync.WaitGroup, Wait, then add the partial sums")
}
