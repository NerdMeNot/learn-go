package squares

import "sync"

// Squares returns the square of every number, computing each one in its own
// goroutine. The result is in the same order as nums, and has the same length.
// It must not race: run the tests with `go test -race`.
func Squares(nums []int) []int {
	out := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Go(func() {
			out[i] = n * n
		})
	}
	wg.Wait()
	return out
}
