package lazy

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadsOnce(t *testing.T) {
	var calls atomic.Int32
	get := Cached(func() (string, error) {
		calls.Add(1)
		time.Sleep(10 * time.Millisecond) // slow, so the callers overlap
		return "config", nil
	})
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if v, err := get(); v != "config" || err != nil {
				t.Errorf("got %q, %v; want \"config\", nil", v, err)
			}
		})
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("load ran %d times, want 1", n)
	}
}

func TestKeepsTheError(t *testing.T) {
	var calls atomic.Int32
	boom := errors.New("no such file")
	get := Cached(func() (string, error) {
		calls.Add(1)
		return "", boom
	})
	for range 3 {
		if _, err := get(); err != boom {
			t.Errorf("got error %v, want %v", err, boom)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("load ran %d times, want 1: an error is cached too", n)
	}
}
