// A job that takes 2.5s, scheduled every second: what happens to the runs in between.
package main

import (
	"flag"
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	skip := flag.Bool("skip", false, "wrap jobs in cron.SkipIfStillRunning")
	flag.Parse()

	opts := []cron.Option{cron.WithSeconds()}
	if *skip {
		opts = append(opts, cron.WithChain(cron.SkipIfStillRunning(cron.DiscardLogger)))
	}
	c := cron.New(opts...)
	var (
		mu                    sync.Mutex
		starts, running, most int
	)
	first := make(chan struct{}, 1)
	c.AddFunc("* * * * * *", func() {
		mu.Lock()
		starts++
		running++
		most = max(most, running)
		mu.Unlock()
		select {
		case first <- struct{}{}:
		default:
		}
		time.Sleep(2500 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
	})
	c.Start()
	<-first
	time.Sleep(2200 * time.Millisecond) // two more ticks happen while the first run sleeps
	<-c.Stop().Done()
	fmt.Println("runs started:", starts, "- most at once:", most)
}
