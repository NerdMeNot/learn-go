// A job that panics, with and without an AfterJobRunsWithPanic listener.
package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
)

func main() {
	listen := flag.Bool("listen", false, "add an AfterJobRunsWithPanic listener")
	flag.Parse()

	clock := clockwork.NewFakeClockAt(time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC))
	s, err := gocron.NewScheduler(gocron.WithClock(clock))
	if err != nil {
		panic(err)
	}
	var opts []gocron.JobOption
	if *listen {
		opts = append(opts, gocron.WithEventListeners(gocron.AfterJobRunsWithPanic(
			func(_ uuid.UUID, name string, recovered any) {
				fmt.Printf("job %q panicked: %v\n", name, recovered)
			})))
	}
	done := make(chan int)
	n := 0
	_, err = s.NewJob(gocron.DurationJob(time.Minute), gocron.NewTask(func() {
		n++
		defer func() { done <- n }()
		if n == 1 {
			var counts map[string]int
			counts["first"]++ // a nil map: panics
		}
	}), append(opts, gocron.WithName("report"))...)
	if err != nil {
		panic(err)
	}
	s.Start()
	for range 2 {
		clock.BlockUntilContext(context.Background(), 1)
		clock.Advance(time.Minute)
		fmt.Println("run", <-done, "returned")
	}
	if err := s.Shutdown(); err != nil {
		panic(err)
	}
}
