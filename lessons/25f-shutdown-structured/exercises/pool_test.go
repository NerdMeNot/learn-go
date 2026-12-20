package pool

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCloseDrainsTheQueue(t *testing.T) {
	p := New(2)
	var done atomic.Int32
	for range 10 {
		if err := p.Submit(func() { time.Sleep(5 * time.Millisecond); done.Add(1) }); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Close(context.Background()); err != nil {
		t.Fatalf("Close = %v, want nil", err)
	}
	if done.Load() != 10 {
		t.Fatalf("%d jobs done when Close returned, want all 10", done.Load())
	}
}

func TestSubmitAfterClose(t *testing.T) {
	p := New(1)
	p.Close(context.Background())
	if err := p.Submit(func() {}); !errors.Is(err, ErrClosed) {
		t.Fatalf("Submit after Close = %v, want ErrClosed (and no panic)", err)
	}
	if err := p.Close(context.Background()); err != nil {
		t.Fatalf("a second Close = %v, want nil", err)
	}
}

func TestCloseTimesOut(t *testing.T) {
	p := New(1)
	release := make(chan struct{})
	p.Submit(func() { <-release })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := p.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close with a stuck job = %v, want context.DeadlineExceeded", err)
	}
	close(release)
}

func TestSubmitRacesWithClose(t *testing.T) {
	for range 50 {
		p := New(4)
		var accepted, ran atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				if p.Submit(func() { ran.Add(1) }) == nil {
					accepted.Add(1)
				}
			})
		}
		p.Close(context.Background()) // while the submitters run
		wg.Wait()
		if ran.Load() != accepted.Load() {
			t.Fatalf("%d jobs accepted but %d ran: an accepted job was lost", accepted.Load(), ran.Load())
		}
	}
}
