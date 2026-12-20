package pool

import (
	"context"
	"runtime"
	"slices"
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

func feed(nums ...int) <-chan int {
	ch := make(chan int, len(nums))
	for _, n := range nums {
		ch <- n
	}
	close(ch)
	return ch
}

func TestEveryJob(t *testing.T) {
	var got []int
	for v := range Workers(context.Background(), 3, feed(1, 2, 3, 4, 5, 6, 7), func(x int) int { return x * x }) {
		got = append(got, v)
	}
	slices.Sort(got)
	if want := []int{1, 4, 9, 16, 25, 36, 49}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNoJobs(t *testing.T) {
	done := make(chan struct{})
	go func() {
		for range Workers(context.Background(), 2, feed(), func(x int) int { return x }) {
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("the output was never closed for an empty, closed jobs channel")
	}
}

func TestZeroWorkersMeansOne(t *testing.T) {
	var got []int
	for v := range Workers(context.Background(), 0, feed(5), func(x int) int { return x + 1 }) {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{6}) {
		t.Fatalf("got %v with n=0, want [6]", got)
	}
}

func TestCancelWhileNobodyReads(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int) // never closed
	out := Workers(ctx, 4, jobs, func(x int) int { return x })
	jobs <- 1 // one worker now holds a result nobody reads
	cancel()
	if after := settled(before); after > before {
		t.Fatalf("goroutines: %d before, %d after cancel: a worker is stuck on a receive or a send", before, after)
	}
	if _, ok := <-out; ok {
		// a result may slip out before the close; the channel must still close after it
		if _, ok := <-out; ok {
			t.Fatal("output still open after cancel")
		}
	}
}
