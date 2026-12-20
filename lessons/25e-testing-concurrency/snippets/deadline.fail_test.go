package jobs

import (
	"testing"
	"time"
)

// TestBounded waits for the result, but not past a deadline of its own, set from
// t.Deadline (the end of go test's -timeout) minus a margin for cleanup.
func TestBounded(t *testing.T) {
	results := make(chan int) // nothing will ever be sent: the bug under test
	limit := 5 * time.Second
	if d, ok := t.Deadline(); ok {
		limit = time.Until(d) - 500*time.Millisecond
	}
	done := make(chan int, 1)
	go func() { done <- Wait(results) }()
	select {
	case v := <-done:
		t.Log("got", v)
	case <-time.After(limit):
		t.Fatalf("no result after %v", limit.Round(100*time.Millisecond))
	}
}

// TestUnbounded waits with no deadline of its own: only -timeout ends it.
func TestUnbounded(t *testing.T) {
	Wait(make(chan int))
}
