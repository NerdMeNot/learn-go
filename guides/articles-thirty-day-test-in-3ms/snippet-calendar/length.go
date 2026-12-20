package trial

import "time"

// Length is how long the trial lasts, for somebody who signs up at this moment.
func Length(signup time.Time) time.Duration {
	// same time of day, thirty calendar days later, however many hours that is
	return signup.AddDate(0, 0, 30).Sub(signup)
}
