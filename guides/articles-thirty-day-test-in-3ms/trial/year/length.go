package trial

import "time"

// Length is how long the trial lasts, for somebody who signs up at this moment.
func Length(signup time.Time) time.Duration {
	return 30 * Day
}
