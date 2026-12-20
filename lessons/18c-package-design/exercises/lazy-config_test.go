package config

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNotCalledUntilAsked(t *testing.T) {
	var calls atomic.Int32
	Lazy(func() (Config, error) { calls.Add(1); return Config{}, nil })
	if n := calls.Load(); n != 0 {
		t.Errorf("load ran %d times before anyone asked", n)
	}
}

func TestCalledOnce(t *testing.T) {
	var calls atomic.Int32
	get := Lazy(func() (Config, error) {
		calls.Add(1)
		return Config{Port: 8080}, nil
	})
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if c, err := get(); err != nil || c.Port != 8080 {
				t.Errorf("get() = %v, %v; want {8080}, nil", c, err)
			}
		})
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("load ran %d times, want 1", n)
	}
}

func TestErrorIsKept(t *testing.T) {
	var calls atomic.Int32
	bad := errors.New("no config file")
	get := Lazy(func() (Config, error) { calls.Add(1); return Config{}, bad })
	for range 3 {
		if _, err := get(); !errors.Is(err, bad) {
			t.Errorf("get() error = %v, want %v", err, bad)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("load ran %d times, want 1 (the error is the result too)", n)
	}
}
