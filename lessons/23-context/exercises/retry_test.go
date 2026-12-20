package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errFlaky = errors.New("flaky")

func TestSucceedsOnThirdTry(t *testing.T) {
	calls := 0
	err := Do(context.Background(), 5, time.Millisecond, func(context.Context) error {
		calls++
		if calls < 3 {
			return errFlaky
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("got err %v after %d calls, want nil after 3", err, calls)
	}
}

func TestGivesUpWithLastError(t *testing.T) {
	calls := 0
	err := Do(context.Background(), 3, time.Millisecond, func(context.Context) error {
		calls++
		return errFlaky
	})
	if !errors.Is(err, errFlaky) || calls != 3 {
		t.Fatalf("got err %v after %d calls, want errFlaky after 3", err, calls)
	}
}

func TestStopsDuringTheWait(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	calls := 0
	start := time.Now()
	err := Do(ctx, 10, time.Hour, func(context.Context) error {
		calls++
		return errFlaky
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
	if calls != 1 || time.Since(start) > time.Second {
		t.Fatalf("made %d calls in %v; want 1 call, then stop at the deadline", calls, time.Since(start))
	}
}

func TestCancelledBeforeTheFirstTry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := Do(ctx, 3, time.Millisecond, func(context.Context) error {
		calls++
		return nil
	})
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("got err %v after %d calls, want context.Canceled and no calls", err, calls)
	}
}

func TestNoWaitAfterTheLastTry(t *testing.T) {
	start := time.Now()
	_ = Do(context.Background(), 1, time.Hour, func(context.Context) error { return errFlaky })
	if time.Since(start) > time.Second {
		t.Fatal("Do waited after the last attempt")
	}
}
