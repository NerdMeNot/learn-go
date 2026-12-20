package headers

import (
	"bytes"
	"testing"
)

func TestHeaders(t *testing.T) {
	big := bytes.Repeat([]byte("abcdefgh"), 1<<14) // 128 KiB
	short := []byte("hi")
	got := Headers([][]byte{big, short, {}}, 4)
	if len(got) != 3 {
		t.Fatalf("got %d headers, want 3", len(got))
	}
	for i, want := range []string{"abcd", "hi", ""} {
		if string(got[i]) != want {
			t.Errorf("header %d = %q, want %q", i, got[i], want)
		}
	}
	if cap(got[0]) >= len(big) {
		t.Errorf("header 0 has capacity %d: it still shares the file's array", cap(got[0]))
	}
	big[0] = 'X' // the caller reuses its buffer
	if got[0][0] != 'a' {
		t.Error("changing the file changed the header: it isn't a copy")
	}
}

func TestNoFiles(t *testing.T) {
	if got := Headers(nil, 8); len(got) != 0 {
		t.Errorf("Headers(nil) = %v, want no headers", got)
	}
}
