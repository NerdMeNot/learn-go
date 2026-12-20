package allocs

import "testing"

func TestKeySprintfAllocs(t *testing.T) {
	n := testing.AllocsPerRun(100, func() {
		KeySprintf(42)
	})
	if n != 0 {
		t.Errorf("KeySprintf: %v allocations per call, want 0", n)
	}
}

func TestKeyAppendAllocs(t *testing.T) {
	buf := make([]byte, 0, 32)
	n := testing.AllocsPerRun(100, func() {
		buf = KeyAppend(buf[:0], 42)
	})
	if n != 0 {
		t.Errorf("KeyAppend: %v allocations per call, want 0", n)
	}
}
