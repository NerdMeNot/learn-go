package registry

import (
	"errors"
	"strings"
	"testing"
)

func TestRegisterAndLookup(t *testing.T) {
	r := New()
	r.Register("upper", strings.ToUpper)
	up, err := r.Lookup("upper")
	if err != nil {
		t.Fatalf("Lookup(upper): %v", err)
	}
	if got := up("go"); got != "GO" {
		t.Errorf("upper(go) = %q, want GO", got)
	}
}

func TestUnknown(t *testing.T) {
	_, err := New().Lookup("rot13")
	if !errors.Is(err, ErrUnknown) {
		t.Fatalf("Lookup(rot13) error = %v, want one that wraps ErrUnknown", err)
	}
	if !strings.Contains(err.Error(), "rot13") {
		t.Errorf("error %q does not name the transform", err)
	}
}

func TestRegistriesAreSeparate(t *testing.T) {
	a, b := New(), New()
	a.Register("upper", strings.ToUpper)
	if _, err := b.Lookup("upper"); err == nil {
		t.Error("b sees a transform registered on a: the state is shared")
	}
}

func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	f()
}

func TestRegisterPanics(t *testing.T) {
	r := New()
	r.Register("upper", strings.ToUpper)
	mustPanic(t, "registering upper twice", func() { r.Register("upper", strings.ToLower) })
	mustPanic(t, "registering nil", func() { r.Register("none", nil) })
}
