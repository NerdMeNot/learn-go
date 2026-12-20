// The same signup, split into pieces so a worker can be killed in the middle of the trial.
//
//	./signup worker      run a worker until it is killed
//	./signup start       start the workflow and return
//	./signup result      wait for the workflow to finish
//	./signup history     print the events the server has stored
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

func Signup(ctx workflow.Context, email string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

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

func ChargeCard(ctx context.Context, email string) (string, error) {
	note(fmt.Sprintf("charged the card of %s (attempt %d)", email, activity.GetInfo(ctx).Attempt))
	return "receipt-1001", nil
}

func SendReceipt(ctx context.Context, email, receipt string) error {
	note(fmt.Sprintf("emailed %s to %s (attempt %d)", receipt, email, activity.GetInfo(ctx).Attempt))
	return nil
}

// note stands in for the outside world: a card was charged, an email went out.
// Once a line is in ledger.txt, no restart can take it back.
func note(line string) {
	fmt.Println(line)
	f, err := os.OpenFile("ledger.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	fmt.Fprintln(f, line)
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

	case "result":
		var result string
		if err := c.GetWorkflow(ctx, "signup-ada", "").Get(ctx, &result); err != nil {
			log.Fatal(err)
		}
		fmt.Println("result:", result)

	case "history":
		it := c.GetWorkflowHistory(ctx, "signup-ada", "", false, 0)
		for it.HasNext() {
			e, err := it.Next()
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%3d  %s\n", e.GetEventId(), e.GetEventType())
		}
	}
}
