package tally

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestTally(t *testing.T) {
	var out bytes.Buffer // a Writer that keeps what was written
	if err := Tally(strings.NewReader("a\nb\nc\n"), &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "3 lines\n" {
		t.Errorf("report = %q, want %q", got, "3 lines\n")
	}
}

func TestTallyReadError(t *testing.T) {
	broken := errors.New("disk on fire")
	err := Tally(iotest.ErrReader(broken), &bytes.Buffer{}) // every Read fails
	if !errors.Is(err, broken) {
		t.Fatalf("Tally = %v, want it to wrap %v", err, broken)
	}
	t.Log("Tally returned:", err)
}

// failWriter is a hand-written fake for the other side: a Writer whose disk is full.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestTallyWriteError(t *testing.T) {
	if err := Tally(strings.NewReader("a\n"), failWriter{}); err == nil {
		t.Fatal("Tally ignored the write error")
	}
}
