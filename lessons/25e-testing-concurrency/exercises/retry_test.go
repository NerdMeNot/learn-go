package retry

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("down")

func TestWaitsDouble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var at []time.Duration
		err := Do(t.Context(), 4, time.Second, func() error {
			at = append(at, time.Since(start))
			return errDown
		})
		if !errors.Is(err, errDown) {
			t.Fatalf("err = %v, want f's last error", err)
		}
		want := []time.Duration{0, time.Second, 3 * time.Second, 7 * time.Second}
		if len(at) != len(want) {
			t.Fatalf("f was called at %v, want %v", at, want)
		}
		for i := range want {
			if at[i] != want[i] {
				t.Fatalf("f was called at %v, want %v (waits of 1s, 2s, 4s)", at, want)
			}
		}
	})
}

func TestStopsOnSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		err := Do(t.Context(), 5, time.Second, func() error {
			calls++
			if calls == 2 {
				return nil
			}
			return errDown
		})
		if err != nil || calls != 2 {
			t.Fatalf("err = %v after %d calls, want nil after 2", err, calls)
		}
	})
}

func TestCancelDuringWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		start := time.Now()
		time.AfterFunc(1500*time.Millisecond, cancel) // cancel in the middle of the second wait
		err := Do(ctx, 10, time.Second, func() error { return errDown })
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if took := time.Since(start); took != 1500*time.Millisecond {
			t.Fatalf("Do returned %v after the start, want 1.5s: it must stop waiting when ctx is cancelled", took)
		}
	})
}

func TestZeroAttempts(t *testing.T) {
	calls := 0
	if err := Do(context.Background(), 0, time.Second, func() error { calls++; return errDown }); err != nil || calls != 0 {
		t.Fatalf("Do with 0 attempts: err = %v, calls = %d; want nil and 0", err, calls)
	}
}
