package gen

import (
	"context"
	"runtime"
	"slices"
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

func TestAll(t *testing.T) {
	var got []int
	for v := range Count(context.Background(), 5) {
		got = append(got, v)
	}
	if want := []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestZero(t *testing.T) {
	for v := range Count(context.Background(), 0) {
		t.Fatalf("Count(0) yielded %d; want a closed, empty channel", v)
	}
}

func TestStopEarlyNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		ctx, cancel := context.WithCancel(context.Background())
		for v := range Count(ctx, 1_000_000) {
			if v == 3 {
				break // stop reading early
			}
		}
		cancel()
	}
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before, %d after: the generators are still blocked", before, after)
	}
}
