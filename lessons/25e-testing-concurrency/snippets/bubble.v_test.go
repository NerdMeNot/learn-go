package remind

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestRemind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var rang atomic.Bool
		Remind(10*time.Minute, func() { rang.Store(true) })

		synctest.Sleep(10*time.Minute - time.Nanosecond)
		if rang.Load() {
			t.Fatal("it ran too early")
		}
		synctest.Sleep(time.Nanosecond)
		if !rang.Load() {
			t.Fatal("the reminder has not run")
		}
		t.Log("time passed in the bubble:", time.Since(start))
	})
}
