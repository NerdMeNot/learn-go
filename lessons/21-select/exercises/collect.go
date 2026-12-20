package collect

import "time"

// Collect reads values from in until in is closed or until limit has passed
// since Collect was called, whichever comes first, and returns what it read.
// The limit is for the whole call, not for the gap between two values.
func Collect(in <-chan int, limit time.Duration) []int {
	panic("TODO: make one timer before the loop (time.After(limit)), then for-select on in and the timer")
}
