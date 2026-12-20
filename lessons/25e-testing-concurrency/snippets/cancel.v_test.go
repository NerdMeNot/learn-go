package poll

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestEveryStopsOnCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		calls := 0
		done := Every(ctx, func() { calls++ })

		synctest.Sleep(3500 * time.Millisecond) // 3.5s of fake time: three ticks
		cancel()
		synctest.Wait() // until the poller has reacted to the cancel

		select {
		case <-done:
		default:
			t.Fatal("Every was cancelled, but its goroutine has not finished")
		}
		if calls != 3 {
			t.Fatalf("f ran %d times in 3.5s, want 3", calls)
		}
		t.Logf("f ran %d times; stopped at %v", calls, time.Now().Format(time.TimeOnly))
	})
}
