package store

import (
	"errors"
	"fmt"
	"testing"
)

func TestDirect(t *testing.T) {
	key, ok := MissingKey(&NotFoundError{Key: "ana"})
	if !ok || key != "ana" {
		t.Fatalf("MissingKey(*NotFoundError) = %q, %v; want \"ana\", true", key, ok)
	}
}

// A type assertion err.(*NotFoundError) fails here: the outer error is
// fmt's wrapper type.
func TestWrapped(t *testing.T) {
	err := fmt.Errorf("loading user: %w", &NotFoundError{Key: "bo"})
	key, ok := MissingKey(err)
	if !ok || key != "bo" {
		t.Fatalf("MissingKey(wrapped) = %q, %v; want \"bo\", true", key, ok)
	}
}

func TestOther(t *testing.T) {
	for _, err := range []error{nil, errors.New("disk full")} {
		if key, ok := MissingKey(err); ok {
			t.Errorf("MissingKey(%v) = %q, true; want false", err, key)
		}
	}
}
