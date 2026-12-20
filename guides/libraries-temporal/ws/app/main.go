// A signup that charges a card, waits out a short trial, then emails a receipt.
// One program: it starts a worker, runs the workflow, and prints its history.
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	tlog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Signup(ctx workflow.Context, email string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

	var receipt string
	if err := workflow.ExecuteActivity(ctx, ChargeCard, email).Get(ctx, &receipt); err != nil {
		return "", err
	}
	// The free trial. Imagine 14 days here; the workflow wouldn't mind.
	if err := workflow.Sleep(ctx, 2*time.Second); err != nil {
		return "", err
	}
	if err := workflow.ExecuteActivity(ctx, SendReceipt, email, receipt).Get(ctx, nil); err != nil {
		return "", err
	}
	return "signed up " + email + ", " + receipt, nil
}

func ChargeCard(ctx context.Context, email string) (string, error) {
	fmt.Println("charging the card of", email)
	return "receipt-1001", nil
}

func SendReceipt(ctx context.Context, email, receipt string) error {
	fmt.Printf("emailing %s to %s (attempt %d)\n", receipt, email, activity.GetInfo(ctx).Attempt)
	return nil
}

func main() {
	ctx := context.Background()
	c, err := client.Dial(client.Options{HostPort: "127.0.0.1:7233", Logger: tlog.NewStructuredLogger(slog.New(slog.DiscardHandler))})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	w := worker.New(c, "signup", worker.Options{})
	w.RegisterWorkflow(Signup)
	w.RegisterActivity(ChargeCard)
	w.RegisterActivity(SendReceipt)
	if err := w.Start(); err != nil {
		log.Fatal(err)
	}
	defer w.Stop()

	run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        "signup-ada",
		TaskQueue: "signup",
	}, Signup, "ada@example.com")
	if err != nil {
		log.Fatal(err)
	}
	var result string
	if err := run.Get(ctx, &result); err != nil {
		log.Fatal(err)
	}
	fmt.Println("result:", result)

	// The workflow's whole life is a list of events stored by the server.
	fmt.Println("\nhistory of signup-ada:")
	it := c.GetWorkflowHistory(ctx, "signup-ada", "", false, 0)
	for it.HasNext() {
		e, err := it.Next()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%3d  %s\n", e.GetEventId(), e.GetEventType())
	}
}
