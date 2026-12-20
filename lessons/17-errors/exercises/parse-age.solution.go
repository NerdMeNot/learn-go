package age

import (
	"errors"
	"fmt"
	"strconv"
)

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
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("age %q: %w", s, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("age %q: %w", s, ErrNegative)
	}
	if n > 150 {
		return 0, fmt.Errorf("age %q: %w", s, ErrTooOld)
	}
	return n, nil
}
