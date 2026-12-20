package first

import (
	"runtime"
	"testing"
	"time"
)

// settled waits up to a second for the goroutine count to fall to want.
func settled(want int) int {
	n := runtime.NumGoroutine()
	for i := 0; i < 100 && n > want; i++ {
		time.Sleep(10 * time.Millisecond)
		n = runtime.NumGoroutine()
	}
	return n
}

func TestFastestWins(t *testing.T) {
	got := First(
		func() string { time.Sleep(50 * time.Millisecond); return "slow" },
		func() string { return "fast" },
		func() string { time.Sleep(30 * time.Millisecond); return "medium" },
	)
	if got != "fast" {
		t.Fatalf("First = %q, want %q", got, "fast")
	}
}

func TestNone(t *testing.T) {
	if got := First(); got != "" {
		t.Fatalf("First() = %q, want \"\"", got)
	}
}

func TestNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		First(
			func() string { return "a" },
			func() string { time.Sleep(time.Millisecond); return "b" },
			func() string { time.Sleep(2 * time.Millisecond); return "c" },
		)
	}
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before, %d after: the losers are still blocked", before, after)
	}
}
