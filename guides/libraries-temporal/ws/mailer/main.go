// A workflow with one activity: send a welcome email (a line appended to outbox.txt),
// then update a CRM (five seconds of sleep). Long enough to kill the worker in between.
//
//	./mailer start       start the workflow and return
//	./mailer worker      run a worker until it is killed
//	./mailer result      wait for the workflow to finish
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	tlog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Welcome(ctx workflow.Context, email string) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})
	return workflow.ExecuteActivity(ctx, SendWelcome, email).Get(ctx, nil)
}

func SendWelcome(ctx context.Context, email string) error {
	attempt := activity.GetInfo(ctx).Attempt
	if err := sendEmail(email, attempt); err != nil {
		return err
	}
	fmt.Printf("attempt %d: email sent. updating the CRM, which takes 5s\n", attempt)

	select {
	case <-time.After(5 * time.Second):
		fmt.Printf("attempt %d: CRM updated. done\n", attempt)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// sendEmail stands in for a call to a mail provider. Once it has returned, the email is gone.
func sendEmail(to string, attempt int32) error {
	f, err := os.OpenFile("outbox.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "to %s: welcome aboard! (sent by attempt %d)\n", to, attempt)
	return err
}

func main() {
	ctx := context.Background()
	c, err := client.Dial(client.Options{HostPort: "127.0.0.1:7233", Logger: tlog.NewStructuredLogger(slog.New(slog.DiscardHandler))})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	switch os.Args[1] {
	case "start":
		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        "welcome-ada",
			TaskQueue: "welcome",
		}, Welcome, "ada@example.com")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("started", run.GetID())

	case "worker":
		w := worker.New(c, "welcome", worker.Options{})
		w.RegisterWorkflow(Welcome)
		w.RegisterActivity(SendWelcome)
		if err := w.Start(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("worker started")
		<-worker.InterruptCh()
		w.Stop()

	case "result":
		start := time.Now()
		if err := c.GetWorkflow(ctx, "welcome-ada", "").Get(ctx, nil); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("workflow completed after %s\n", time.Since(start).Round(time.Second))
	}
}
