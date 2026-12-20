package shop

import "time"

// IsOpen reports whether the Paris shop is open at the instant t. The shop opens
// Monday to Friday, from 09:00 up to (not including) 17:30, Paris time. t may be
// in any time zone: the same instant is open or closed wherever it is written.
func IsOpen(t time.Time) bool {
	panic("TODO: load Europe/Paris, convert t with t.In(loc), then check Weekday(), Hour() and Minute()")
}
