package store

import (
	"errors"
	"fmt"
)

// NotFoundError says which key was missing.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return fmt.Sprintf("%q not found", e.Key) }

// MissingKey reports whether err is, or wraps, a *NotFoundError, and if so
// which key it was about. err may be nil.
func MissingKey(err error) (string, bool) {
	_ = errors.As
	panic("TODO: var nf *NotFoundError; if errors.As(err, &nf) return nf.Key, true")
}
