package debounce

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// Every test runs in a synctest bubble: the delays are fake, so the tests are instant
// and give the same answer on every run.

func TestOneCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var n atomic.Int32
		d := New(time.Second, func() { n.Add(1) })
		d.Call()
		synctest.Sleep(time.Second - time.Nanosecond)
		if n.Load() != 0 {
			t.Fatal("f ran before the delay was up")
		}
		synctest.Sleep(time.Nanosecond)
		if n.Load() != 1 {
			t.Fatalf("f ran %d times after the delay, want 1", n.Load())
		}
	})
}

func TestBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var n atomic.Int32
		d := New(time.Second, func() { n.Add(1) })
		for range 10 {
			d.Call()
			synctest.Sleep(900 * time.Millisecond) // each call comes before the delay is up
		}
		if n.Load() != 0 {
			t.Fatalf("f ran %d times during the burst, want 0", n.Load())
		}
		synctest.Sleep(100 * time.Millisecond)
		if n.Load() != 1 {
			t.Fatalf("f ran %d times after the burst, want exactly 1", n.Load())
		}
	})
}

func TestStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var n atomic.Int32
		d := New(time.Second, func() { n.Add(1) })
		d.Stop() // nothing pending: must not panic
		d.Call()
		d.Stop()
		synctest.Sleep(time.Hour)
		if n.Load() != 0 {
			t.Fatalf("f ran %d times after Stop, want 0", n.Load())
		}
	})
}
