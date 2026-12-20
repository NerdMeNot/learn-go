package remind

import "time"

// Remind runs f after d. You don't wait: f runs later, on its own goroutine.
func Remind(d time.Duration, f func()) {
	time.AfterFunc(d, f)
}
