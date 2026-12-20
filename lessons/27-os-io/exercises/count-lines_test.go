package lines

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCount(t *testing.T) {
	long := strings.Repeat("x", 200_000)
	cases := []struct {
		name, text string
		want       int
	}{
		{"empty", "", 0},
		{"one line, no newline", "a", 1},
		{"one line", "a\n", 1},
		{"last line without newline", "a\nb", 2},
		{"blank line in the middle", "a\n\nb\n", 3},
		{"a 200,000-byte line", "start\n" + long + "\nend\n", 3},
	}
	for _, c := range cases {
		got, err := Count(strings.NewReader(c.text))
		if err != nil || got != c.want {
			t.Errorf("%s: Count = %d, %v; want %d, nil", c.name, got, err, c.want)
		}
	}
}

func TestCountDataWithEOF(t *testing.T) {
	// The last bytes and io.EOF arrive from one Read call.
	got, err := Count(iotest.DataErrReader(strings.NewReader("a\nb\nc")))
	if err != nil || got != 3 {
		t.Errorf("Count = %d, %v; want 3, nil", got, err)
	}
}

func TestCountReadError(t *testing.T) {
	boom := errors.New("disk on fire")
	_, err := Count(iotest.ErrReader(boom))
	if !errors.Is(err, boom) {
		t.Errorf("Count returned error %v; want %v", err, boom)
	}
}
