package signup

import "fmt"

// NameError says what is wrong with a name.
type NameError struct{ Reason string }

func (e *NameError) Error() string { return "bad name: " + e.Reason }

// checkName returns nil when the name is fine. Its result type is the
// concrete *NameError, which is the trap: see "The nil error that isn't nil" in the lesson.
func checkName(name string) *NameError {
	if name == "" {
		return &NameError{Reason: "empty"}
	}
	if len(name) > 20 {
		return &NameError{Reason: fmt.Sprintf("%d bytes, the limit is 20", len(name))}
	}
	return nil
}

// Validate returns an error if the name is bad, and a nil error if it is
// fine. It must use checkName.
func Validate(name string) error {
	panic("TODO: call checkName; return nil (a real nil error) when it found nothing")
}
