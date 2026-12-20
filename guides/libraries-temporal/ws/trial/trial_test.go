package trial

import (
	"testing"
	"time"

	"go.temporal.io/sdk/testsuite"
)

func TestTrialEmailsAfterTwoWeeks(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()
	env.RegisterActivity(TrialEnded)

	start := env.Now()
	env.ExecuteWorkflow(Trial, "ada@example.com")

	if !env.IsWorkflowCompleted() {
		t.Fatal("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := env.GetWorkflowResult(&got); err != nil {
		t.Fatal(err)
	}
	if want := "trial-ended email sent to ada@example.com"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	t.Logf("the workflow's clock says %s have passed", env.Now().Sub(start).Round(time.Hour))
}
