package trial

import (
	"testing"
	"time"
)

func TestTrialExpires(t *testing.T) {
	const month = 30 * time.Millisecond // close enough

	trial := Start(month)

	if !trial.Active() {
		t.Fatal("brand new trial, and it's already over")
	}

	time.Sleep(month)

	if trial.Active() {
		t.Fatal("it's been a month and they're still on the free trial")
	}
}
