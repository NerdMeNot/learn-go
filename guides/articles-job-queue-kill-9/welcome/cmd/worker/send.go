package main

import (
	"context"
	"fmt"

	"example.com/welcome/mail"
	"example.com/welcome/queue"
)

func sendWelcome(ctx context.Context, mailer *mail.Client, job queue.Job) error {
	return mailer.Send(ctx, mail.Message{
		To:      job.Email,
		Subject: "Welcome!",
		// One welcome email per user, however many times this job runs.
		IdempotencyKey: fmt.Sprintf("welcome-%d", job.UserID),
	})
}
