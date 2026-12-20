package parallel

import "testing"

func TestKey(t *testing.T) {
	t.Parallel()
	if got := Key(42); got != "user:42" {
		t.Errorf("Key(42) = %q", got)
	}
}

func TestKeyAllocs(t *testing.T) {
	t.Parallel()
	if n := testing.AllocsPerRun(100, func() { Key(42) }); n > 1 {
		t.Errorf("Key: %v allocations per call, want at most 1", n)
	}
}
