// A job that panics, with and without cron.Recover.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/robfig/cron/v3"
)

func main() {
	withRecover := flag.Bool("recover", false, "wrap jobs in cron.Recover")
	flag.Parse()

	var opts []cron.Option
	if *withRecover {
		// A logger without timestamps, so the output is the same on every run.
		logger := cron.PrintfLogger(log.New(os.Stdout, "cron: ", 0))
		opts = append(opts, cron.WithChain(cron.Recover(logger)))
	}
	c := cron.New(append(opts, cron.WithSeconds())...)
	runs := make(chan int)
	n := 0
	c.AddFunc("* * * * * *", func() {
		n++
		if n == 1 {
			var counts map[string]int
			counts["first"]++ // a nil map: panics
		}
		runs <- n
	})
	c.Start()
	fmt.Println("run", <-runs, "finished")
	c.Stop()
}
