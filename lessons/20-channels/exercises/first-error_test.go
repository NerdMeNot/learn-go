package first

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

var errDisk = errors.New("disk full")

func ok() error   { return nil }
func fail() error { return errDisk }

func TestCheckAllPass(t *testing.T) {
	if err := Check([]func() error{ok, ok, ok}); err != nil {
		t.Errorf("Check = %v; want nil", err)
	}
}

func TestCheckOneFails(t *testing.T) {
	if err := Check([]func() error{ok, fail, ok}); !errors.Is(err, errDisk) {
		t.Errorf("Check = %v; want %v", err, errDisk)
	}
}

func TestCheckNone(t *testing.T) {
	if err := Check(nil); err != nil {
		t.Errorf("Check(nil) = %v; want nil", err)
	}
}

func TestCheckLeavesNoGoroutines(t *testing.T) {
	before := runtime.NumGoroutine()
	checks := []func() error{fail, ok, ok, ok, ok, ok, ok, ok}
	for range 50 {
		Check(checks)
	}
	// Give finishing goroutines up to a second to exit.
	after := runtime.NumGoroutine()
	for i := 0; i < 100 && after > before; i++ {
		time.Sleep(10 * time.Millisecond)
		after = runtime.NumGoroutine()
	}
	if after > before {
		t.Errorf("%d goroutines before, %d after: some are blocked forever on a send", before, after)
	}
}
