package signup

import (
	"errors"
	"fmt"
	"testing"
)

func TestValidUserGivesNil(t *testing.T) {
	err := Validate(User{Name: "Ana", Email: "ana@example.com"})
	if err != nil {
		t.Fatalf("Validate(valid user) = %#v; want an error that is == nil (a nil *FieldError inside an error is not nil)", err)
	}
}

func TestFieldErrors(t *testing.T) {
	cases := []struct {
		u            User
		field, probl string
	}{
		{User{Name: "", Email: "ana@example.com"}, "Name", "required"},
		{User{Name: "", Email: ""}, "Name", "required"},
		{User{Name: "Ana", Email: "ana.example.com"}, "Email", "not an email address"},
	}
	for _, c := range cases {
		err := Validate(c.u)
		// Callers usually wrap; errors.As must still find the FieldError.
		wrapped := fmt.Errorf("sign up: %w", err)
		var fe *FieldError
		if !errors.As(wrapped, &fe) {
			t.Errorf("Validate(%+v) = %v; want a *FieldError", c.u, err)
			continue
		}
		if fe.Field != c.field || fe.Problem != c.probl {
			t.Errorf("Validate(%+v): got %s/%s, want %s/%s", c.u, fe.Field, fe.Problem, c.field, c.probl)
		}
	}
}
