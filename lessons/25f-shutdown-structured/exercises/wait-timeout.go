package shutdown

import (
	"sync"
	"time"
)

// WaitTimeout waits for wg, but for at most d. It reports whether wg finished
// in time. The goroutine it may start must end once wg finishes.
func WaitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	panic("TODO: wg.Wait() in a goroutine that closes a channel, and a select on it and a timer")
}
