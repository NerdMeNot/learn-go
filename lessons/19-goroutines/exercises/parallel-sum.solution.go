package sum

import "sync"

// Sum adds up nums using `parts` goroutines, each summing one contiguous part of
// the slice. With parts <= 0, use 1. With more parts than numbers, some parts
// are empty. Each goroutine writes its partial sum to its own element of a slice
// of partial sums; add those up after every goroutine has finished.
func Sum(nums []int, parts int) int {
	if parts <= 0 {
		parts = 1
	}
	partial := make([]int, parts)
	size := (len(nums) + parts - 1) / parts // round up, so every number is in a part
	var wg sync.WaitGroup
	for p := range parts {
		lo := min(p*size, len(nums))
		hi := min(lo+size, len(nums))
		wg.Go(func() {
			for _, n := range nums[lo:hi] {
				partial[p] += n
			}
		})
	}
	wg.Wait()
	total := 0
	for _, s := range partial {
		total += s
	}
	return total
}
