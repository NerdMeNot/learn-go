// Validation by hand: a constructor that refuses to build a Signup that breaks a rule.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"unicode/utf8"
)

// Signup is a new account. Build one with NewSignup, which checks every rule.
type Signup struct {
	email string
	name  string
	age   int
	tags  []string
}

// FieldError is one broken rule, named by the JSON field it is about.
type FieldError struct {
	Field, Msg string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Msg }

// NewSignup checks every rule and returns all the problems at once, joined.
func NewSignup(email, name string, age int, tags []string) (Signup, error) {
	var errs []error
	bad := func(field, format string, a ...any) {
		errs = append(errs, &FieldError{field, fmt.Sprintf(format, a...)})
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		bad("email", "%q is not an email address", email)
	}
	if n := utf8.RuneCountInString(name); n < 1 || n > 50 {
		bad("name", "must be 1 to 50 characters")
	}
	if age < 13 || age > 130 {
		bad("age", "must be between 13 and 130, got %d", age)
	}
	if len(tags) > 5 {
		bad("tags", "at most 5, got %d", len(tags))
	}
	for i, t := range tags {
		if n := utf8.RuneCountInString(t); n < 1 || n > 20 {
			bad(fmt.Sprintf("tags[%d]", i), "must be 1 to 20 characters")
		}
	}
	if err := errors.Join(errs...); err != nil {
		return Signup{}, err
	}
	return Signup{email, name, age, tags}, nil
}

// request is the JSON body. It is only decoded, never trusted: NewSignup checks it.
type request struct {
	Email string   `json:"email"`
	Name  string   `json:"name"`
	Age   int      `json:"age"`
	Tags  []string `json:"tags"`
}

func check(body []byte) []string {
	var r request
	if err := json.Unmarshal(body, &r); err != nil {
		return []string{"bad JSON: " + err.Error()}
	}
	_, err := NewSignup(r.Email, r.Name, r.Age, r.Tags)
	if err == nil {
		return nil
	}
	var out []string
	for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
		out = append(out, e.Error())
	}
	return out
}

func main() { demo(check) }
