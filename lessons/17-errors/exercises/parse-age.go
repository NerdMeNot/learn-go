package age

import "errors"

// ErrNegative and ErrTooOld are the sentinels callers check with errors.Is.
var (
	ErrNegative = errors.New("age is negative")
	ErrTooOld   = errors.New("age is over 150")
)

// ParseAge turns text such as "42" into an age. Every error it returns starts
// with `age "<input>": ` and wraps the cause with %w:
//   - text that is not a whole number wraps strconv's error (a *strconv.NumError),
//   - a negative number wraps ErrNegative,
//   - a number over 150 wraps ErrTooOld.
func ParseAge(s string) (int, error) {
	panic(`TODO: strconv.Atoi, then fmt.Errorf("age %q: %w", s, ...) for each failure`)
}
