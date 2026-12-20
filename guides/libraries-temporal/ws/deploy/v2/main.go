// Version 2 of the signup workflow, as it was deployed.
//
//	./signup-v2 start       start the workflow and return
//	./signup-v2 worker      run a worker until it is killed
//	./signup-v2 history     print the failures the server has stored for the workflow
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	tlog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Signup(ctx workflow.Context, email string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

	// New in this deploy: write an audit record before charging.
	if err := workflow.ExecuteActivity(ctx, Audit, email).Get(ctx, nil); err != nil {
		return "", err
	}
	var receipt string
	if err := workflow.ExecuteActivity(ctx, ChargeCard, email).Get(ctx, &receipt); err != nil {
		return "", err
	}
	if err := workflow.Sleep(ctx, 20*time.Second); err != nil { // the free trial
		return "", err
	}
	if err := workflow.ExecuteActivity(ctx, SendReceipt, email, receipt).Get(ctx, nil); err != nil {
		return "", err
	}
	return "signed up " + email + ", " + receipt, nil
}

func Audit(ctx context.Context, email string) error {
	fmt.Println("audit record for", email)
	return nil
}

func ChargeCard(ctx context.Context, email string) (string, error) {
	fmt.Println("charging the card of", email)
	return "receipt-1001", nil
}

func SendReceipt(ctx context.Context, email, receipt string) error {
	fmt.Printf("emailing %s to %s\n", receipt, email)
	return nil
}

func main() {
	ctx := context.Background()
	c, err := client.Dial(client.Options{HostPort: "127.0.0.1:7233", Logger: tlog.NewStructuredLogger(slog.New(slog.DiscardHandler))})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	switch os.Args[1] {
	case "worker":
		w := worker.New(c, "signup", worker.Options{})
		w.RegisterWorkflow(Signup)
		w.RegisterActivity(ChargeCard)
		w.RegisterActivity(SendReceipt)
		w.RegisterActivity(Audit)
		if err := w.Start(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("worker started")
		<-worker.InterruptCh()
		w.Stop()

	case "start":
		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        "signup-ada",
			TaskQueue: "signup",
		}, Signup, "ada@example.com")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("started", run.GetID())

	case "history":
		it := c.GetWorkflowHistory(ctx, "signup-ada", "", false, enums.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
		for it.HasNext() {
			e, err := it.Next()
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%3d  %s\n", e.GetEventId(), e.GetEventType())
			if f := e.GetWorkflowTaskFailedEventAttributes(); f != nil {
				fmt.Printf("     cause: %s\n     %s\n", f.GetCause(), f.GetFailure().GetMessage())
			}
		}
	}
}
