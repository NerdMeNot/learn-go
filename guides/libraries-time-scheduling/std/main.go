// A scheduler with nothing but the time package: one loop that sleeps until the next run,
// where "the next run" is a function. An interval and a daily time are two such functions.
package main

import (
	"context"
	"fmt"
	"time"
)

// every returns a schedule that runs d after the previous run.
func every(d time.Duration) func(time.Time) time.Time {
	return func(now time.Time) time.Time { return now.Add(d) }
}

// daily returns a schedule that runs when the wall clock in loc reads hour:min.
func daily(hour, min int, loc *time.Location) func(time.Time) time.Time {
	return func(now time.Time) time.Time {
		now = now.In(loc)
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, min, 0, 0, loc)
		if !next.After(now) {
			next = time.Date(now.Year(), now.Month(), now.Day()+1, hour, min, 0, 0, loc)
		}
		return next
	}
}

// run calls job at each time next returns, until ctx is done.
func run(ctx context.Context, next func(time.Time) time.Time, job func()) {
	for {
		timer := time.NewTimer(time.Until(next(time.Now())))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			job()
		}
	}
}

func main() {
	// The schedules are plain functions, so they can be checked from a fixed time.
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	from := time.Date(2026, 3, 6, 12, 0, 0, 0, ny) // a Friday, two days before clocks go forward
	for _, s := range []struct {
		name string
		next func(time.Time) time.Time
	}{
		{"every 90m", every(90 * time.Minute)},
		{"daily 09:00", daily(9, 0, ny)},
		{"daily 02:30", daily(2, 30, ny)},
	} {
		fmt.Printf("%-12s", s.name)
		t := from
		for range 4 {
			t = s.next(t)
			fmt.Print("  ", t.Format("Mon Jan 2 15:04 MST"))
		}
		fmt.Println()
	}

	// The same loop for real: every 100ms, stopped by a context after 350ms.
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	runs := 0
	run(ctx, every(100*time.Millisecond), func() { runs++ })
	fmt.Println("runs before the context ended:", runs)

	// A one-off job: time.AfterFunc, cancelled before it fires.
	t := time.AfterFunc(time.Hour, func() { fmt.Println("never printed") })
	fmt.Println("stopped before it ran:", t.Stop())
}
