package trial

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestReminderTriesAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tries := 0
		trial := Start(30*Day, func() error {
			tries++
			if tries == 1 {
				return errors.New("mail server is having a moment")
			}
			return nil
		})

		synctest.Sleep(27 * Day) // the first try has just failed
		if !trial.Active() {
			t.Fatal("a failed email shouldn't end anybody's trial")
		}

		synctest.Sleep(time.Minute) // time for the second try
		if !trial.Reminded() {
			t.Fatal("the second try never happened")
		}
	})
}
