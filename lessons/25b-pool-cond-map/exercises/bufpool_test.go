package bufpool

import (
	"strings"
	"testing"
)

func TestJoin(t *testing.T) {
	cases := [][]string{nil, {"a"}, {"a", "b", "c"}, {"héllo", "日本", ""}}
	for _, parts := range cases {
		if got, want := Join(parts, ", "), strings.Join(parts, ", "); got != want {
			t.Errorf("Join(%q) = %q, want %q", parts, got, want)
		}
	}
}

func TestResultsAreIndependent(t *testing.T) {
	first := Join([]string{"hello", "ana"}, ", ")
	second := Join([]string{"hi", "bo"}, ", ")
	if first != "hello, ana" || second != "hi, bo" {
		t.Errorf("got %q and %q: a result shares memory with a pooled buffer", first, second)
	}
}

func TestBuffersComeBackEmpty(t *testing.T) {
	b := getBuffer()
	b.WriteString("left over")
	putBuffer(b)
	for range 10 {
		b := getBuffer()
		if b.Len() != 0 {
			t.Fatalf("getBuffer returned a buffer holding %q", b.String())
		}
		putBuffer(b)
	}
}

func TestBigBuffersAreDropped(t *testing.T) {
	big := getBuffer()
	big.Grow(1 << 20)
	putBuffer(big)
	for range 10 {
		b := getBuffer()
		if b.Cap() > maxKept {
			t.Fatalf("getBuffer returned a buffer of %d bytes; buffers over %d should be dropped", b.Cap(), maxKept)
		}
		putBuffer(b)
	}
}

func TestOneAllocation(t *testing.T) {
	parts := []string{"order", "7", "shipped"}
	if n := testing.AllocsPerRun(100, func() { Join(parts, " ") }); n > 1 {
		t.Errorf("Join allocates %v times per call; want 1 (the result)", n)
	}
}
