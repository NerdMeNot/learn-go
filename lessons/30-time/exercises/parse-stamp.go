package stamps

import "time"

// ParseStamp reads a time written the French way, "28/11/2026 15:30", as a time in
// Paris, and returns it. Text in any other shape is an error.
func ParseStamp(s string) (time.Time, error) {
	panic("TODO: write the layout with the reference time (02 for the day, 01 for the month, 15:04), and use time.ParseInLocation")
}
