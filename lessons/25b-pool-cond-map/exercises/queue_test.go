package queue

import (
	"sync"
	"testing"
	"time"
)

func TestFIFO(t *testing.T) {
	q := New(3)
	q.Put(1)
	q.Put(2)
	q.Put(3)
	for want := 1; want <= 3; want++ {
		if got := q.Get(); got != want {
			t.Fatalf("Get() = %d, want %d", got, want)
		}
	}
}

func TestPutWaitsWhenFull(t *testing.T) {
	q := New(1)
	q.Put(1)
	done := make(chan bool)
	go func() {
		q.Put(2) // the queue is full: this must wait
		done <- true
	}()
	select {
	case <-done:
		t.Fatal("Put returned while the queue was full")
	case <-time.After(50 * time.Millisecond):
	}
	if got := q.Get(); got != 1 {
		t.Fatalf("Get() = %d, want 1", got)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Put still waiting after Get made room")
	}
}

func TestManyGoroutines(t *testing.T) {
	q := New(2)
	var wg sync.WaitGroup
	for p := range 4 {
		wg.Go(func() {
			for i := range 250 {
				q.Put(p*1000 + i)
			}
		})
	}
	sums := make([]int, 4)
	for c := range 4 {
		wg.Go(func() {
			for range 250 {
				sums[c] += q.Get()
			}
		})
	}
	finished := make(chan bool)
	go func() { wg.Wait(); finished <- true }()
	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		t.Fatal("producers and consumers are stuck: a wake-up was lost")
	}
	want := 0
	for p := range 4 {
		for i := range 250 {
			want += p*1000 + i
		}
	}
	if got := sums[0] + sums[1] + sums[2] + sums[3]; got != want {
		t.Errorf("total of the items taken = %d, want %d", got, want)
	}
}
