package trial

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTrialExpires(t *testing.T) {
	clock := &fakeClock{}
	trial := Start(clock, 30*Day, func() {})

	clock.Advance(30*Day - time.Second)
	if !trial.Active() {
		t.Fatal("one second to go, and we've already kicked them out")
	}

	clock.Advance(time.Second)
	if trial.Active() {
		t.Fatal("it's been thirty days and they're still on the free trial")
	}
}

func TestNoReminderOnDay10(t *testing.T) {
	clock := &fakeClock{}
	sent := false
	Start(clock, 30*Day, func() { sent = true })

	clock.Advance(10 * Day)
	if sent {
		t.Fatal("we nagged them on day 10")
	}
}

func TestReminderOnDay27(t *testing.T) {
	clock := &fakeClock{}
	sent := false
	Start(clock, 30*Day, func() { sent = true })

	clock.Advance(27 * Day)
	if !sent {
		t.Fatal("it's day 27 and nobody sent the reminder")
	}
}

func TestGivesUpOnASlowMailServer(t *testing.T) {
	clock := &fakeClock{}

	result := make(chan error)
	go func() {
		result <- SendReminder(t.Context(), func(ctx context.Context) error {
			<-ctx.Done() // a mail server that never answers
			return ctx.Err()
		})
	}()

	clock.Advance(10 * time.Second) // that ought to do it

	started := time.Now()
	err := <-result
	t.Logf("sat here for %v", time.Since(started).Round(time.Second))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want a timeout, got %v", err)
	}
}
