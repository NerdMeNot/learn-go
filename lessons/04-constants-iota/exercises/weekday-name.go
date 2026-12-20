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

// Name returns the day's name ("Sunday" for Sunday), or "unknown" for any value that is
// not one of the seven days: Weekday(7) and Weekday(-1) must not panic.
func Name(d Weekday) string {
	panic("TODO: look the name up in a slice of seven strings, after checking d is between Sunday and Saturday")
}
