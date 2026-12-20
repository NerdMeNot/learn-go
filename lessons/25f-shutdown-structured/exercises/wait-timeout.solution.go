package shutdown

import (
	"sync"
	"time"
)

// WaitTimeout waits for wg, but for at most d. It reports whether wg finished
// in time. The goroutine it may start must end once wg finishes.
func WaitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done) // a close never blocks, so this goroutine ends with wg
	}()
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-done:
		return true
	case <-t.C:
		return false
	}
}
