package shutdown

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func settled(want int) int {
	n := runtime.NumGoroutine()
	for i := 0; i < 100 && n > want; i++ {
		time.Sleep(10 * time.Millisecond)
		n = runtime.NumGoroutine()
	}
	return n
}

func TestFinishesInTime(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() { time.Sleep(10 * time.Millisecond) })
	if !WaitTimeout(&wg, time.Second) {
		t.Fatal("WaitTimeout = false, but the work took 10ms of a 1s budget")
	}
}

func TestTimesOut(t *testing.T) {
	var wg sync.WaitGroup
	release := make(chan struct{})
	wg.Go(func() { <-release })
	start := time.Now()
	if WaitTimeout(&wg, 30*time.Millisecond) {
		t.Fatal("WaitTimeout = true, but the work never finished")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatal("WaitTimeout waited far longer than its timeout")
	}
	close(release)
}

func TestEmptyGroup(t *testing.T) {
	var wg sync.WaitGroup
	if !WaitTimeout(&wg, time.Millisecond) {
		t.Fatal("WaitTimeout on an empty WaitGroup = false, want true at once")
	}
}

func TestHelperEndsWithTheGroup(t *testing.T) {
	before := runtime.NumGoroutine()
	var wg sync.WaitGroup
	release := make(chan struct{})
	wg.Go(func() { <-release })
	for range 10 {
		WaitTimeout(&wg, time.Millisecond) // each call may leave a waiter behind...
	}
	close(release) // ...until the group finishes
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before, %d after the group finished", before, after)
	}
}
