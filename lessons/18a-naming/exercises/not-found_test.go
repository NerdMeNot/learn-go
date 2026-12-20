package stock

import (
	"errors"
	"testing"
)

var counts = map[string]int{"ana": 3, "cy": 0}

func TestFound(t *testing.T) {
	n, err := Lookup(counts, "ana")
	if err != nil || n != 3 {
		t.Errorf(`Lookup("ana") = %d, %v; want 3, nil`, n, err)
	}
}

// A key that is there with the value 0 is found, not missing.
func TestFoundZero(t *testing.T) {
	n, err := Lookup(counts, "cy")
	if err != nil || n != 0 {
		t.Errorf(`Lookup("cy") = %d, %v; want 0, nil`, n, err)
	}
}

func TestMissing(t *testing.T) {
	_, err := Lookup(counts, "bo")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) is false for %v", err)
	}
	var nf *NotFoundError
	if !errors.As(err, &nf) || nf.Key != "bo" {
		t.Fatalf("errors.As did not find a *NotFoundError with Key \"bo\" in %v", err)
	}
	if got, want := err.Error(), `key "bo": not found`; got != want {
		t.Errorf("message: got %q, want %q", got, want)
	}
}

// Missing from a nil map is still missing, not a panic.
func TestNilMap(t *testing.T) {
	if _, err := Lookup(nil, "ana"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Lookup(nil, \"ana\"): got %v, want ErrNotFound", err)
	}
}
