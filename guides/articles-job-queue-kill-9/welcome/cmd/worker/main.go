// Command worker sends the welcome emails queued in the jobs table. On SIGTERM
// it stops claiming jobs, gives the ones in flight -grace to finish, and gives
// back the ones that don't.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"example.com/welcome/mail"
	"example.com/welcome/queue"
)

func main() {
	id := flag.String("id", "A", "this worker's name, in the logs and the jobs table")
	dbPath := flag.String("db", "jobs.db", "the SQLite database")
	mailURL := flag.String("mail", "http://localhost:4025", "the mail provider's API")
	n := flag.Int("concurrency", 4, "jobs in flight at once")
	drain := flag.Bool("drain", false, "exit once no job is queued or running")
	grace := flag.Duration("grace", 10*time.Second, "on SIGTERM, how long jobs in flight get to finish")
	flag.Parse()
	log.SetFlags(0)
	log.SetPrefix(*id + ": ")

	db, err := queue.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	mailer := mail.NewClient(*mailURL)

	// stop is cancelled by SIGTERM (what a deploy, `kill` or `docker stop`
	// sends) or Ctrl-C: no new jobs after that. work is the jobs' own context,
	// cancelled only when the grace period is over.
	stop, stopped := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stopped()
	work, cancelWork := context.WithCancel(context.Background())
	defer cancelWork()

	var wg sync.WaitGroup
	for range *n {
		wg.Go(func() {
			for stop.Err() == nil {
				job, err := queue.Claim(work, db, *id)
				if errors.Is(err, queue.ErrEmpty) {
					if *drain && finished(work, db) {
						return
					}
					sleep(stop, 50*time.Millisecond)
					continue
				}
				if err != nil {
					log.Printf("claim: %v", err)
					sleep(stop, 50*time.Millisecond)
					continue
				}
				run(work, db, mailer, job)
			}
		})
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
		log.Print("no jobs left")
		return
	case <-stop.Done():
	}
	log.Printf("shutting down: no new jobs; the ones in flight have %v", *grace)
	time.AfterFunc(*grace, cancelWork)
	<-done
	log.Print("stopped")
}

// finished reports whether every job is done or dead.
func finished(ctx context.Context, db *sql.DB) bool {
	n, err := queue.Pending(ctx, db)
	return err == nil && n == 0
}

// sleep waits for d, or until ctx is done.
func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
