package collect

import "time"

// Collect reads values from in until in is closed or until limit has passed
// since Collect was called, whichever comes first, and returns what it read.
// The limit is for the whole call, not for the gap between two values.
func Collect(in <-chan int, limit time.Duration) []int {
	got := []int{}
	deadline := time.After(limit) // one timer for the whole call
	for {
		select {
		case v, ok := <-in:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-deadline:
			return got
		}
	}
}
