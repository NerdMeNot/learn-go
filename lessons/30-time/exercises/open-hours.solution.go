package shop

import "time"

// IsOpen reports whether the Paris shop is open at the instant t. The shop opens
// Monday to Friday, from 09:00 up to (not including) 17:30, Paris time. t may be
// in any time zone: the same instant is open or closed wherever it is written.
func IsOpen(t time.Time) bool {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		panic(err) // the zone database is missing from this system
	}
	local := t.In(paris)
	if day := local.Weekday(); day == time.Saturday || day == time.Sunday {
		return false
	}
	minutes := local.Hour()*60 + local.Minute()
	return minutes >= 9*60 && minutes < 17*60+30
}
