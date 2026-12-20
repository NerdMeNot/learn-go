// A workflow that waits with the standard library's time.Sleep instead of workflow.Sleep.
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"time"

	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	tlog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Trial(ctx workflow.Context) (string, error) {
	time.Sleep(3 * time.Second) // the free trial
	return "trial is over", nil
}

func main() {
	ctx := context.Background()
	c, err := client.Dial(client.Options{HostPort: "127.0.0.1:7233", Logger: tlog.NewStructuredLogger(slog.New(slog.DiscardHandler))})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	w := worker.New(c, "trial", worker.Options{})
	w.RegisterWorkflow(Trial)
	if err := w.Start(); err != nil {
		log.Fatal(err)
	}
	defer w.Stop()

	run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        "trial-ada",
		TaskQueue: "trial",
	}, Trial)
	if err != nil {
		log.Fatal(err)
	}

	// Give it ten seconds. A workflow that is waiting is allowed to take as long as it likes.
	waitCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var result string
	if err := run.Get(waitCtx, &result); err != nil {
		fmt.Println("no result after 10s:", err)
	} else {
		fmt.Println("result:", result)
	}

	it := c.GetWorkflowHistory(ctx, "trial-ada", "", false, enums.HISTORY_EVENT_FILTER_TYPE_ALL_EVENT)
	shown := 0
	for it.HasNext() {
		e, err := it.Next()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%3d  %s\n", e.GetEventId(), e.GetEventType())
		if f := e.GetWorkflowTaskFailedEventAttributes(); f != nil {
			fmt.Printf("     cause: %s\n     %s\n", f.GetCause(), f.GetFailure().GetMessage())
		}
		if shown++; shown == 8 {
			fmt.Println("     ...")
			break
		}
	}
}
