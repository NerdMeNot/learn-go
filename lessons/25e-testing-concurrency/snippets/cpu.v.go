package work

import (
	"runtime"
	"sync"
)

// Squares squares every number, one goroutine per number.
func Squares(nums []int) []int {
	out := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Go(func() { out[i] = n * n })
	}
	wg.Wait()
	return out
}

// Procs reports GOMAXPROCS, so a test can show what it ran with.
func Procs() int { return runtime.GOMAXPROCS(0) }
