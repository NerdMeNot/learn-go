package memo

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestOncePerKey(t *testing.T) {
	var calls atomic.Int64
	m := New(func(key string) (int, error) {
		calls.Add(1)
		time.Sleep(10 * time.Millisecond) // slow, so the callers overlap
		return len(key), nil
	})
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for _, k := range []string{"a", "bb", "ccc"} {
				if v, err := m.Get(k); v != len(k) || err != nil {
					t.Errorf("Get(%q) = %d, %v; want %d, nil", k, v, err, len(k))
				}
			}
		})
	}
	wg.Wait()
	if n := calls.Load(); n != 3 {
		t.Errorf("compute ran %d times for 3 keys, want 3", n)
	}
}

func TestErrorIsRemembered(t *testing.T) {
	var calls atomic.Int64
	boom := errors.New("not found")
	m := New(func(string) (int, error) {
		calls.Add(1)
		return 0, boom
	})
	for range 3 {
		if _, err := m.Get("x"); err != boom {
			t.Errorf("Get(\"x\") error = %v, want %v", err, boom)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("compute ran %d times, want 1: an error is remembered too", n)
	}
}
