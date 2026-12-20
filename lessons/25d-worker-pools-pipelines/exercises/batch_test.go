package batch

import (
	"context"
	"fmt"
	"runtime"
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

func collect[T any](ch <-chan []T) [][]T {
	var all [][]T
	for b := range ch {
		all = append(all, b)
	}
	return all
}

func TestFullBatches(t *testing.T) {
	in := make(chan int)
	go func() {
		for i := 1; i <= 7; i++ {
			in <- i
		}
		close(in)
	}()
	got := collect(Batch(context.Background(), in, 3, time.Hour))
	if fmt.Sprint(got) != "[[1 2 3] [4 5 6] [7]]" {
		t.Fatalf("got %v, want [[1 2 3] [4 5 6] [7]] (the last, short batch is sent when in closes)", got)
	}
}

func TestWaitFlushesAPartialBatch(t *testing.T) {
	in := make(chan string)
	out := Batch(context.Background(), in, 10, 30*time.Millisecond)
	in <- "a"
	in <- "b"
	select {
	case b := <-out:
		if fmt.Sprint(b) != "[a b]" {
			t.Fatalf("got %v, want [a b]", b)
		}
	case <-time.After(time.Second):
		t.Fatal("a partial batch was not sent after wait")
	}
	close(in)
	if rest := collect(out); len(rest) != 0 {
		t.Fatalf("after the flush, got %v; want no more batches (never an empty one)", rest)
	}
}

func TestEmptyInput(t *testing.T) {
	in := make(chan int)
	close(in)
	if got := collect(Batch(context.Background(), in, 2, time.Millisecond)); len(got) != 0 {
		t.Fatalf("got %v from an empty input, want nothing", got)
	}
}

func TestCancelWithNobodyReading(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	in := make(chan int) // never closed
	out := Batch(ctx, in, 1, time.Hour)
	in <- 1 // a full batch now waits for a reader that never comes
	cancel()
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before, %d after cancel", before, after)
	}
	for range out { // must be closed
	}
}
