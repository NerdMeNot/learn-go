package count

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"
)

var _ io.Writer = (*CountingWriter)(nil)

func TestCountsAndPassesOn(t *testing.T) {
	var buf bytes.Buffer
	c := &CountingWriter{Writer: &buf}
	fmt.Fprint(c, "héllo, ")
	fmt.Fprint(c, "gopher")
	if buf.String() != "héllo, gopher" {
		t.Errorf("underlying writer got %q, want %q", buf.String(), "héllo, gopher")
	}
	if c.N != 14 {
		t.Errorf("N = %d, want 14 (bytes, not letters)", c.N)
	}
}

// short accepts at most 3 bytes per write, then fails.
type short struct{ got []byte }

func (s *short) Write(p []byte) (int, error) {
	n := min(len(p), 3)
	s.got = append(s.got, p[:n]...)
	return n, errors.New("disk full")
}

func TestCountsOnlyWhatWasWritten(t *testing.T) {
	c := &CountingWriter{Writer: &short{}}
	n, err := c.Write([]byte("abcdef"))
	if n != 3 || err == nil || c.N != 3 {
		t.Errorf("Write = %d, %v; N = %d; want 3, disk full; N = 3", n, err, c.N)
	}
}

func TestFlushReachesABufferedWriter(t *testing.T) {
	var buf bytes.Buffer
	c := &CountingWriter{Writer: bufio.NewWriter(&buf)}
	fmt.Fprint(c, "buffered")
	if buf.Len() != 0 {
		t.Fatalf("bufio wrote early: %q", buf.String())
	}
	if err := c.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if buf.String() != "buffered" {
		t.Errorf("after Flush the buffer holds %q, want %q", buf.String(), "buffered")
	}
}

func TestFlushWithoutAFlusher(t *testing.T) {
	c := &CountingWriter{Writer: io.Discard}
	if err := c.Flush(); err != nil {
		t.Errorf("Flush on io.Discard = %v, want nil", err)
	}
}
