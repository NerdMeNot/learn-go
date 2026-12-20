package signup

import "strings"

// FieldError says which field is wrong and why.
type FieldError struct {
	Field   string
	Problem string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Problem }

type User struct {
	Name  string
	Email string
}

// Validate returns a *FieldError for the first problem it finds (Name, then
// Email: an empty Name is "required", an Email without "@" is "not an email
// address"), and nil when the user is valid. A valid user must give an error
// that is == nil, so `if err := Validate(u); err != nil` works for callers.
func Validate(u User) error {
	if u.Name == "" {
		return &FieldError{Field: "Name", Problem: "required"}
	}
	if !strings.Contains(u.Email, "@") {
		return &FieldError{Field: "Email", Problem: "not an email address"}
	}
	return nil
}
