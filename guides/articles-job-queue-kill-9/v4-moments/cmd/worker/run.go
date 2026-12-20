package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"example.com/welcome/mail"
	"example.com/welcome/queue"
)

// run sends one job's email and records how it went. It's the same run as
// before, with three places where we can ask it to hold still.
func run(ctx context.Context, db *sql.DB, mailer *mail.Client, job queue.Job) {
	log.Printf("job %d: sending to %s, attempt %d", job.ID, job.Email, job.Attempt)

	freezeAt("before-send")
	if err := sendWelcome(ctx, mailer, job); err != nil {
		log.Printf("job %d: %v", job.ID, err)
		if err := queue.Fail(ctx, db, job, err); err != nil {
			log.Printf("job %d: recording the failure: %v", job.ID, err)
		}
		return
	}

	freezeAt("after-answer")
	if err := queue.Complete(ctx, db, job); err != nil {
		log.Printf("job %d: sent, but %v", job.ID, err)
		return
	}

	freezeAt("after-done")
	log.Printf("job %d: sent", job.ID)
}

// freezeAt stops the worker dead still if FREEZE names this point, and leaves
// a file behind to say it got here. moments.sh waits for the file, then does
// the kill -9 from outside.
func freezeAt(point string) {
	if os.Getenv("FREEZE") == point {
		os.WriteFile("frozen", nil, 0o644)
		time.Sleep(time.Hour)
	}
}
