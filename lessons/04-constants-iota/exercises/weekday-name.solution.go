package week

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

var names = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

// Name returns the day's name ("Sunday" for Sunday), or "unknown" for any value that is
// not one of the seven days: Weekday(7) and Weekday(-1) must not panic.
func Name(d Weekday) string {
	if d < Sunday || d > Saturday {
		return "unknown"
	}
	return names[d]
}
