// robfig/cron v3: parse cron specs, print when each would run next, then run a real scheduler.
package main

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	// A Friday, two days before clocks go forward in New York.
	show(time.Date(2026, 3, 6, 12, 0, 0, 0, ny),
		"0 9 * * 1-5",           // 09:00 on weekdays
		"@every 90m",            // an interval
		"30 2 * * *",            // 02:30 every day
		"CRON_TZ=UTC 0 9 * * *", // 09:00 in UTC, whatever the time zone of the times passed in
		"0 9 8-14 * 2",          // meant: the second Tuesday of the month
		"0 0 31 2 *",            // February 31st
		"*/5 * * * * *",         // every five seconds, with a seconds field
	)
	every, _ := cron.ParseStandard("@every 300ms")
	from := time.Date(2026, 3, 6, 12, 0, 0, 0, ny)
	fmt.Println("  @every 300ms            next run after", every.Next(from).Sub(from))
	// A Saturday, the day before clocks go back.
	show(time.Date(2026, 10, 31, 12, 0, 0, 0, ny), "30 1 * * *")

	// A real scheduler. cron.New() takes five fields; WithSeconds() makes it six.
	_, err = cron.New().AddFunc("*/5 * * * * *", func() {})
	fmt.Println("cron.New():", err)
	c := cron.New(cron.WithSeconds())
	runs := make(chan int)
	n := 0
	_, err = c.AddFunc("* * * * * *", func() { n++; runs <- n })
	fmt.Println("cron.New(cron.WithSeconds()):", err)
	c.Start()
	for range 3 {
		fmt.Println("run", <-runs)
	}
	<-c.Stop().Done() // Stop stops new runs; its context is done when running jobs return
	fmt.Println("stopped")
}

func show(from time.Time, specs ...string) {
	fmt.Println("from", from.Format("Mon Jan 2 15:04 MST"))
	for _, spec := range specs {
		s, err := cron.ParseStandard(spec)
		if err != nil {
			fmt.Printf("  %-22s  error: %v\n", spec, err)
			continue
		}
		fmt.Printf("  %-22s", spec)
		t := from
		for range 4 {
			t = s.Next(t)
			if t.IsZero() {
				fmt.Print("  0001-01-01 (the zero time)")
				break
			}
			fmt.Print("  ", t.Format("Mon Jan 2 15:04 MST"))
		}
		fmt.Println()
	}
}
