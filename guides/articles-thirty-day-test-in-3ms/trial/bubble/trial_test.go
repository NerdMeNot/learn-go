package trial

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestTrialExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // this line is new
		trial := Start(30 * Day)

		if !trial.Active() {
			t.Fatal("brand new trial, and it's already over")
		}

		time.Sleep(30 * Day) // brb

		if trial.Active() {
			t.Fatal("it's been thirty days and they're still on the free trial")
		}
	})
}
