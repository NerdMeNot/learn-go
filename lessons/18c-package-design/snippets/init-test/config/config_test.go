package config

import "testing"

// TestAddr does not need APP_PORT at all, but it never gets to run without it.
func TestAddr(t *testing.T) {
	Port = 8080
	if got := Addr(); got != ":8080" {
		t.Errorf("Addr() = %q, want %q", got, ":8080")
	}
}
