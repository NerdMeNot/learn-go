package grep

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestGrep(t *testing.T) {
	text := "go is fun\nrust is fun\n\ngo is fast\nno match here"
	var out strings.Builder
	n, err := Grep(&out, strings.NewReader(text), "go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "1: go is fun\n4: go is fast\n"; out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
	if n != 2 {
		t.Errorf("matches = %d, want 2", n)
	}
}

func TestGrepNoInput(t *testing.T) {
	var out strings.Builder
	n, err := Grep(&out, strings.NewReader(""), "go")
	if n != 0 || err != nil || out.Len() != 0 {
		t.Errorf("Grep on empty input = %d, %v, %q; want 0, nil, empty", n, err, out.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) { return 0, errors.New("disk full") }

func TestGrepWriteError(t *testing.T) {
	_, err := Grep(failingWriter{}, strings.NewReader("go\n"), "go")
	if err == nil || err.Error() != "disk full" {
		t.Errorf("error = %v, want the writer's error %q", err, "disk full")
	}
}

func TestGrepReadError(t *testing.T) {
	boom := errors.New("connection reset")
	_, err := Grep(&strings.Builder{}, iotest.ErrReader(boom), "go")
	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want %v", err, boom)
	}
}
