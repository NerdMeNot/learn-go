package collect

import (
	"slices"
	"testing"
	"time"
)

func TestCollectUntilClosed(t *testing.T) {
	in := make(chan int, 3)
	in <- 1
	in <- 2
	in <- 3
	close(in)
	if got := Collect(in, time.Second); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("got %v, want [1 2 3]", got)
	}
}

func TestCollectNothing(t *testing.T) {
	in := make(chan int)
	close(in)
	got := Collect(in, time.Second)
	if got == nil || len(got) != 0 {
		t.Errorf("got %#v, want an empty, non-nil slice", got)
	}
}

func TestCollectStopsAtTheLimit(t *testing.T) {
	in := make(chan int, 2)
	in <- 1
	in <- 2 // never closed: only the limit can end the call
	start := time.Now()
	got := Collect(in, 50*time.Millisecond)
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("got %v, want [1 2]", got)
	}
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("took %v; the limit was 50ms", took)
	}
}

func TestLimitIsForTheWholeCall(t *testing.T) {
	// A value every 30ms for 600ms. A timer made inside the loop starts again on
	// every value and never fires; the limit must cut the stream short.
	in := make(chan int)
	go func() {
		for i := range 20 {
			time.Sleep(30 * time.Millisecond)
			in <- i
		}
		close(in)
	}()
	start := time.Now()
	got := Collect(in, 100*time.Millisecond)
	if took := time.Since(start); took > 400*time.Millisecond {
		t.Errorf("took %v and read %d values; the limit was 100ms for the whole call", took, len(got))
	}
}
