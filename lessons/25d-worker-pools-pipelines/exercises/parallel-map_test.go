package parallel

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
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

func TestOrder(t *testing.T) {
	words := []string{"delta", "a", "charlie", "bb"}
	got, err := Map(context.Background(), 2, words, func(_ context.Context, w string) (string, error) {
		time.Sleep(time.Duration(len(w)) * time.Millisecond) // finish out of order
		return strings.ToUpper(w), nil
	})
	want := []string{"DELTA", "A", "CHARLIE", "BB"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Map = %v, %v; want %v, nil", got, err, want)
	}
}

func TestLimit(t *testing.T) {
	for _, n := range []int{1, 3} {
		var running, most atomic.Int32
		_, err := Map(context.Background(), n, make([]int, 12), func(_ context.Context, _ int) (int, error) {
			now := running.Add(1)
			for m := most.Load(); now > m && !most.CompareAndSwap(m, now); m = most.Load() {
			}
			time.Sleep(5 * time.Millisecond)
			running.Add(-1)
			return 0, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := most.Load(); got != int32(n) {
			t.Errorf("n=%d: at most %d calls ran at once, want exactly %d", n, got, n)
		}
	}
}

func TestZeroLimitMeansOne(t *testing.T) {
	got, err := Map(context.Background(), 0, []int{1, 2}, func(_ context.Context, x int) (int, error) { return x * 10, nil })
	if err != nil || !slices.Equal(got, []int{10, 20}) {
		t.Fatalf("Map with n=0 = %v, %v; want [10 20], nil", got, err)
	}
}

func TestFirstErrorCancelsTheRest(t *testing.T) {
	boom := errors.New("boom")
	start := time.Now()
	_, err := Map(context.Background(), 4, []int{0, 1, 2, 3}, func(ctx context.Context, x int) (int, error) {
		if x == 2 {
			return 0, boom
		}
		select { // the others wait until they are cancelled
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(5 * time.Second):
			return x, nil
		}
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom (the first error, not the others' context canceled)", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("Map waited for the slow calls instead of cancelling them")
	}
}

func TestCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls atomic.Int32
	_, err := Map(ctx, 2, []int{1, 2, 3}, func(_ context.Context, x int) (int, error) { calls.Add(1); return x, nil })
	if !errors.Is(err, context.Canceled) || calls.Load() != 0 {
		t.Fatalf("err = %v with %d calls; want context.Canceled and no calls", err, calls.Load())
	}
}

func TestEmpty(t *testing.T) {
	got, err := Map(context.Background(), 3, []int(nil), func(_ context.Context, x int) (int, error) { return x, nil })
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("Map(nil) = %#v, %v; want an empty, non-nil slice", got, err)
	}
}

func TestNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		Map(context.Background(), 3, []int{1, 2, 3, 4, 5}, func(ctx context.Context, x int) (int, error) {
			if x == 1 {
				return 0, errors.New("fail fast")
			}
			<-ctx.Done()
			return 0, ctx.Err()
		})
	}
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before, %d after", before, after)
	}
}
