package search

import (
	"bytes"
	"runtime/pprof"
	"testing"
	"time"
)

// noLeaks fails t if, when the test ends, any goroutine can never wake up. The
// goroutineleak profile (Go 1.27) asks the garbage collector to find them.
func noLeaks(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		time.Sleep(100 * time.Millisecond) // let goroutines that can finish, finish
		var report bytes.Buffer
		leaks := pprof.Lookup("goroutineleak")
		leaks.WriteTo(&report, 1) // runs the detection, then reports
		if leaks.Count() > 0 {
			t.Errorf("%d goroutines can never finish:\n%s", leaks.Count(), report.Bytes())
		}
	})
}

func TestFirst(t *testing.T) {
	noLeaks(t)
	if got := First(fast, slow, slow); got != "fast" {
		t.Fatalf("First = %q, want %q", got, "fast")
	}
}
