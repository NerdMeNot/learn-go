package stock

import (
	"errors"
	"fmt"
)

// ErrNotFound is the sentinel error: callers check for it with errors.Is.
var ErrNotFound = errors.New("not found")

// NotFoundError says which key was missing. Callers get at it with errors.As.
type NotFoundError struct {
	Key string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("key %q: %v", e.Key, ErrNotFound)
}

// Unwrap lets errors.Is(err, ErrNotFound) see through a *NotFoundError.
func (e *NotFoundError) Unwrap() error {
	return ErrNotFound
}

// Lookup returns the count for key, or a *NotFoundError when the key is missing.
func Lookup(counts map[string]int, key string) (int, error) {
	n, ok := counts[key]
	if !ok {
		return 0, &NotFoundError{Key: key}
	}
	return n, nil
}
