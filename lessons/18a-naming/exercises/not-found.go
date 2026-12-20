package stock

import "errors"

// ErrNotFound is the sentinel error: callers check for it with errors.Is.
var ErrNotFound = errors.New("not found")

// NotFoundError says which key was missing. Callers get at it with errors.As.
type NotFoundError struct {
	Key string
}

func (e *NotFoundError) Error() string {
	panic(`TODO: return a message such as key "bo": not found`)
}

// Unwrap lets errors.Is(err, ErrNotFound) see through a *NotFoundError.
func (e *NotFoundError) Unwrap() error {
	panic("TODO: return ErrNotFound")
}

// Lookup returns the count for key, or a *NotFoundError when the key is missing.
func Lookup(counts map[string]int, key string) (int, error) {
	panic("TODO: use the comma ok form; a key that is there with 0 is not missing")
}
