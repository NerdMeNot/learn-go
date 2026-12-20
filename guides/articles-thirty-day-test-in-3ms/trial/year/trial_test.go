package trial

import (
	"testing"
	"testing/synctest"
	"time"
	_ "time/tzdata"
)

func TestWeKeepOurPromise(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	var cutShort, ranOver int
	var waited time.Duration

	// One customer for every day of 2026, each signing up at noon.
	for day := 1; day <= 365; day++ {
		signup := time.Date(2026, time.January, day, 12, 0, 0, 0, newYork)
		// What the welcome email says: thirty days from today, at noon.
		promised := signup.AddDate(0, 0, 30)

		synctest.Test(t, func(t *testing.T) {
			time.Sleep(time.Until(signup)) // off we go to 2026
			trial := Start(Length(signup))
			ends := signup.Add(Length(signup))

			synctest.Sleep(time.Until(promised) - time.Second)
			if !trial.Active() {
				if cutShort == 0 {
					report(t, signup, promised, ends)
				}
				cutShort++
			}

			synctest.Sleep(time.Second)
			if trial.Active() {
				if ranOver == 0 {
					report(t, signup, promised, ends)
				}
				ranOver++
			}

			synctest.Sleep(2 * Day) // let every trial finish before we leave
			waited += time.Since(signup)
		})
	}

	t.Logf("365 customers, %d days of waiting", waited/Day)
	t.Logf("%3d were locked out before we said they would be", cutShort)
	t.Logf("%3d were still in after we said it was over", ranOver)
	if cutShort+ranOver > 0 {
		t.Fail()
	}
}

func report(t *testing.T, signup, promised, ends time.Time) {
	const layout = "Mon 2 Jan, 15:04"
	t.Logf("signed up %s", signup.Format(layout))
	t.Logf("  we said %s", promised.Format(layout))
	t.Logf("   we did %s", ends.Format(layout))
}
