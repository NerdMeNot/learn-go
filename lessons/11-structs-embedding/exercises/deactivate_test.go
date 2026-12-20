package users

import (
	"slices"
	"testing"
)

func TestDeactivate(t *testing.T) {
	users := []User{{"ana", true}, {"bo", true}, {"ana", true}}
	if got := Deactivate(users, "ana"); got != 2 {
		t.Errorf("Deactivate returned %d, want 2", got)
	}
	want := []User{{"ana", false}, {"bo", true}, {"ana", false}}
	if !slices.Equal(users, want) {
		t.Errorf("users = %v, want %v (were the elements changed, or copies?)", users, want)
	}
}

func TestAlreadyInactive(t *testing.T) {
	users := []User{{"ana", false}}
	if got := Deactivate(users, "ana"); got != 0 {
		t.Errorf("Deactivate returned %d for an inactive user, want 0", got)
	}
}

func TestEmpty(t *testing.T) {
	if got := Deactivate(nil, "ana"); got != 0 {
		t.Errorf("Deactivate(nil) = %d, want 0", got)
	}
}
