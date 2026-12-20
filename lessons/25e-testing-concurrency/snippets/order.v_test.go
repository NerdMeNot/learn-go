package config

import "testing"

func TestLoad(t *testing.T) {
	Load()
	if Mode() != "fast" {
		t.Fatal("Load did not set the mode")
	}
}

// TestMode relies on TestLoad having run first: it never calls Load itself.
func TestMode(t *testing.T) {
	if got := Mode(); got != "fast" {
		t.Fatalf("Mode() = %q, want %q", got, "fast")
	}
}
