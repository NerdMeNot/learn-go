package retry

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestDoBacksOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now() // inside the bubble: a fake clock at midnight UTC, 2000-01-01
		t.Log("fake clock starts at", start.Format(time.DateTime))
		tries := 0
		err := Do(4, func() error {
			tries++
			return errors.New("busy")
		})
		if err == nil || tries != 4 {
			t.Fatalf("Do = %v after %d tries, want an error after 4", err, tries)
		}
		// 1s + 2s + 4s of waiting between four tries, which took no real time at all.
		if got := time.Since(start); got != 7*time.Second {
			t.Errorf("waited %v, want 7s", got)
		}
		t.Log("fake time passed:", time.Since(start))
	})
}
