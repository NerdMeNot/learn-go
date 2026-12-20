package profiling

import (
	"bytes"
	"io"
	"testing"
)

func spin() {
	x := 0
	for i := range 20_000_000 {
		x += i % 7
	}
	_ = x
}

func TestCPUProfileWritesAProfile(t *testing.T) {
	var buf bytes.Buffer
	calls := 0
	if err := CPUProfile(&buf, func() { calls++; spin() }); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("f ran %d times, want 1", calls)
	}
	// A profile is gzip-compressed: it starts with the bytes 0x1f 0x8b.
	if b := buf.Bytes(); len(b) < 2 || b[0] != 0x1f || b[1] != 0x8b {
		t.Errorf("no complete profile in w (%d bytes)", len(b))
	}
}

func TestCPUProfileWhileOneIsRunning(t *testing.T) {
	ran := false
	err := CPUProfile(io.Discard, func() {
		if inner := CPUProfile(io.Discard, func() { ran = true }); inner == nil {
			t.Error("a second CPUProfile while one runs returned no error")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if ran {
		t.Error("the second CPUProfile ran f although profiling was already on")
	}
}
