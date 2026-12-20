package remind

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestRemind(t *testing.T) {
	var rang atomic.Bool
	Remind(5*time.Millisecond, func() { rang.Store(true) })

	time.Sleep(5 * time.Millisecond) // it must have run by now
	if !rang.Load() {
		t.Error("the reminder has not run")
	}
}
