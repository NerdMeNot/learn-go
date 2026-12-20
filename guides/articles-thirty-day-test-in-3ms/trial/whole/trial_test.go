package trial

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestTrialExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := Start(30*Day, func() {})

		synctest.Sleep(30*Day - time.Nanosecond)
		if !trial.Active() {
			t.Fatal("one nanosecond to go, and we've already kicked them out")
		}

		synctest.Sleep(time.Nanosecond)
		if trial.Active() {
			t.Fatal("it's been thirty days and they're still on the free trial")
		}
	})
}

func TestNoReminderOnDay10(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sent := false
		Start(30*Day, func() { sent = true })

		synctest.Sleep(10 * Day)
		if sent {
			t.Fatal("we nagged them on day 10")
		}
	})
}

func TestReminderOnDay27(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		t.Log("they signed up on", time.Now().UTC())
		sent := false
		Start(30*Day, func() {
			sent = true
			t.Log("we reminded them on", time.Now().UTC())
		})

		synctest.Sleep(27 * Day)
		if !sent {
			t.Fatal("it's day 27 and nobody sent the reminder")
		}
	})
}

func TestGivesUpOnASlowMailServer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()

		err := SendReminder(t.Context(), func(ctx context.Context) error {
			<-ctx.Done() // a mail server that never answers
			return ctx.Err()
		})

		t.Logf("sat here for %v", time.Since(started))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("want a timeout, got %v", err)
		}
	})
}
