// Command worker sends the welcome emails queued in the jobs table.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"sync"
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
	flag.Parse()
	log.SetFlags(0)
	log.SetPrefix(*id + ": ")

	db, err := queue.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	mailer := mail.NewClient(*mailURL)
	ctx := context.Background()

	var wg sync.WaitGroup
	for range *n {
		wg.Go(func() {
			for {
				job, err := queue.Claim(ctx, db, *id)
				if errors.Is(err, queue.ErrEmpty) {
					if *drain && finished(ctx, db) {
						return
					}
					time.Sleep(50 * time.Millisecond)
					continue
				}
				if err != nil {
					log.Printf("claim: %v", err)
					time.Sleep(50 * time.Millisecond)
					continue
				}
				run(ctx, db, mailer, job)
			}
		})
	}
	wg.Wait()
	log.Print("no jobs left")
}

// finished reports whether every job is done or failed.
func finished(ctx context.Context, db *sql.DB) bool {
	n, err := queue.Pending(ctx, db)
	return err == nil && n == 0
}
