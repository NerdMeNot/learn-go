package main

import (
	"context"
	"database/sql"
	"log"

	"example.com/welcome/mail"
	"example.com/welcome/queue"
)

// run sends one job's email and records how it went.
func run(ctx context.Context, db *sql.DB, mailer *mail.Client, job queue.Job) {
	log.Printf("job %d: sending to %s, attempt %d", job.ID, job.Email, job.Attempt)
	if err := sendWelcome(ctx, mailer, job); err != nil {
		log.Printf("job %d: %v", job.ID, err)
		if err := queue.Fail(ctx, db, job, err); err != nil {
			log.Printf("job %d: recording the failure: %v", job.ID, err)
		}
		return
	}
	if err := queue.Complete(ctx, db, job); err != nil {
		log.Printf("job %d: sent, but %v", job.ID, err)
		return
	}
	log.Printf("job %d: sent", job.ID)
}
