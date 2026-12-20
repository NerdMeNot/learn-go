package stamps

import "time"

// ParseStamp reads a time written the French way, "28/11/2026 15:30", as a time in
// Paris, and returns it. Text in any other shape is an error.
func ParseStamp(s string) (time.Time, error) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return time.Time{}, err
	}
	return time.ParseInLocation("02/01/2006 15:04", s, paris)
}
