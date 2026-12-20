// A job that is still running when its next run is due, with a fake clock:
// gocron's default, then WithSingletonMode.
package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"
)

func main() {
	try("default")
	try("WithSingletonMode", gocron.WithSingletonMode(gocron.LimitModeReschedule))
}

// try runs a one-minute job that blocks until released, and moves the clock three minutes.
func try(name string, opts ...gocron.JobOption) {
	clock := clockwork.NewFakeClockAt(time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC))
	s, err := gocron.NewScheduler(gocron.WithClock(clock))
	if err != nil {
		panic(err)
	}
	var (
		mu                    sync.Mutex
		starts, running, most int
	)
	release := make(chan struct{})
	_, err = s.NewJob(gocron.DurationJob(time.Minute), gocron.NewTask(func() {
		mu.Lock()
		starts++
		running++
		most = max(most, running)
		mu.Unlock()
		<-release // the job is slow: it finishes only when released
		mu.Lock()
		running--
		mu.Unlock()
	}), opts...)
	if err != nil {
		panic(err)
	}
	s.Start()
	for range 3 {
		clock.BlockUntilContext(context.Background(), 1)
		clock.Advance(time.Minute)
		time.Sleep(100 * time.Millisecond) // real time for the scheduler's goroutines to start the job
	}
	mu.Lock()
	fmt.Printf("%-18s runs started: %d - most at once: %d\n", name, starts, most)
	mu.Unlock()
	close(release)
	if err := s.Shutdown(); err != nil {
		panic(err)
	}
}
