package main

import (
	"context"

	"example.com/welcome/mail"
	"example.com/welcome/queue"
)

func sendWelcome(ctx context.Context, mailer *mail.Client, job queue.Job) error {
	return mailer.Send(ctx, mail.Message{To: job.Email, Subject: "Welcome!"})
}
