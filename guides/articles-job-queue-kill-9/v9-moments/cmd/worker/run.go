package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"time"

	"example.com/welcome/mail"
	"example.com/welcome/queue"
)

// run sends one job's email and records how it went.
func run(ctx context.Context, db *sql.DB, mailer *mail.Client, job queue.Job) {
	log.Printf("job %d: sending to %s, attempt %d", job.ID, job.Email, job.Attempt)
	var err error
	if job.Attempt > queue.MaxAttempts {
		// Claimed again and again and never finished: maybe this job is
		// what kills its workers. Don't run it again.
		err = errors.New("abandoned by its worker too many times")
	} else {
		freezeAt("before-send")
		err = sendWelcome(ctx, mailer, job)
	}
	if err == nil {
		freezeAt("after-answer")
	}

	// ctx is cancelled when a shutdown's grace period runs out, perhaps in the
	// middle of the send. What happened must still be written down, so the
	// database gets a context that isn't cancelled with ctx, and five seconds.
	dbctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	switch {
	case err == nil:
		if err := queue.Complete(dbctx, db, job); err != nil {
			log.Printf("job %d: sent, but %v", job.ID, err)
			return
		}
		freezeAt("after-done")
		log.Printf("job %d: sent", job.ID)
	case ctx.Err() != nil:
		if err := queue.Release(dbctx, db, job); err != nil {
			log.Printf("job %d: release: %v", job.ID, err)
			return
		}
		log.Printf("job %d: unfinished, released", job.ID)
	default:
		wait, ferr := queue.Fail(dbctx, db, job, err)
		switch {
		case ferr != nil:
			log.Printf("job %d: %v, and recording it failed: %v", job.ID, err, ferr)
		case wait == 0:
			log.Printf("job %d: %v; attempt %d of %d, moved to the dead letters", job.ID, err, job.Attempt, queue.MaxAttempts)
		default:
			log.Printf("job %d: %v; attempt %d of %d, next try within %v", job.ID, err, job.Attempt, queue.MaxAttempts, queue.Ceiling(job.Attempt))
		}
	}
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
