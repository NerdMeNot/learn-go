package store

import "testing"

func TestKey(t *testing.T) {
	if got := Key(42); got != "user:42" {
		t.Errorf("Key(42) = %q", got)
	}
}
