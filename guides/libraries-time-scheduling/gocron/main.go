// gocron v2 with a fake clock: define jobs, read their next runs, and make one run
// by moving the clock instead of waiting.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"
)

func main() {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	// A Friday, two days before clocks go forward in New York.
	clock := clockwork.NewFakeClockAt(time.Date(2026, 3, 6, 12, 0, 0, 0, ny))
	s, err := gocron.NewScheduler(gocron.WithClock(clock), gocron.WithLocation(ny))
	if err != nil {
		panic(err)
	}
	defs := []struct {
		name string
		def  gocron.JobDefinition
	}{
		{"cron 0 9 * * 1-5", gocron.CronJob("0 9 * * 1-5", false)},
		{"duration 90m", gocron.DurationJob(90 * time.Minute)},
		{"duration 300ms", gocron.DurationJob(300 * time.Millisecond)},
		{"cron 30 2 * * *", gocron.CronJob("30 2 * * *", false)},
		{"daily at 02:30", gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(2, 30, 0)))},
		{"weekly Tue 09:00", gocron.WeeklyJob(1, gocron.NewWeekdays(time.Tuesday), gocron.NewAtTimes(gocron.NewAtTime(9, 0, 0)))},
		{"cron 0 0 31 2 *", gocron.CronJob("0 0 31 2 *", false)},
		{"cron */5 * * * * *", gocron.CronJob("*/5 * * * * *", false)},
		{"same, seconds on", gocron.CronJob("*/5 * * * * *", true)},
	}
	var jobs []gocron.Job
	for _, d := range defs {
		j, err := s.NewJob(d.def, gocron.NewTask(func() {}), gocron.WithName(d.name))
		if err != nil {
			fmt.Printf("%-20s  error: %v\n", d.name, err)
			continue
		}
		jobs = append(jobs, j)
	}
	s.Start()
	for _, j := range jobs {
		next, err := j.NextRuns(3)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-20s", j.Name())
		for _, t := range next {
			fmt.Print("  ", t.Format("Mon Jan 2 15:04:05.000 MST"))
		}
		fmt.Println()
	}
	if err := s.Shutdown(); err != nil {
		panic(err)
	}

	// The daily 02:30 job for real: move the fake clock to each next run and see when it ran.
	clock = clockwork.NewFakeClockAt(time.Date(2026, 3, 6, 12, 0, 0, 0, ny))
	s, err = gocron.NewScheduler(gocron.WithClock(clock), gocron.WithLocation(ny))
	if err != nil {
		panic(err)
	}
	ran := make(chan time.Time)
	j, err := s.NewJob(gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(2, 30, 0))),
		gocron.NewTask(func() { ran <- clock.Now() }))
	if err != nil {
		panic(err)
	}
	s.Start()
	for range 3 {
		next, err := j.NextRun()
		if err != nil {
			panic(err)
		}
		clock.BlockUntilContext(context.Background(), 1) // the scheduler is waiting on the clock
		clock.Advance(next.Sub(clock.Now()))
		fmt.Println("daily 02:30 ran at", (<-ran).Format("Mon Jan 2 15:04 MST"))
	}
	if err := s.Shutdown(); err != nil {
		panic(err)
	}
}
