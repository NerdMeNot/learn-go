// Package trial is a workflow that waits fourteen days and then emails the customer.
package trial

import (
	"context"
	"time"

	"go.temporal.io/sdk/workflow"
)

func Trial(ctx workflow.Context, email string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	})
	if err := workflow.Sleep(ctx, 14*24*time.Hour); err != nil {
		return "", err
	}
	var sent string
	if err := workflow.ExecuteActivity(ctx, TrialEnded, email).Get(ctx, &sent); err != nil {
		return "", err
	}
	return sent, nil
}

func TrialEnded(ctx context.Context, email string) (string, error) {
	return "trial-ended email sent to " + email, nil
}
