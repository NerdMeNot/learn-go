package words

import (
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"   ", 0},
		{"one", 1},
		{"  two  words ", 2},
		{"tabs\tand\nnewlines", 3},
		{"crème brûlée", 2},
		{"no break", 2}, // a no-break space is a space too
		{"日本語 テキスト", 2},
	}
	for _, c := range cases {
		if got := CountWords(c.in); got != c.want {
			t.Errorf("CountWords(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestCountWordsAllocs(t *testing.T) {
	text := strings.Repeat("the quick brown fox ", 50)
	if n := testing.AllocsPerRun(100, func() { CountWords(text) }); n != 0 {
		t.Errorf("CountWords allocates %v times per call, want 0", n)
	}
}

func BenchmarkCountWords(b *testing.B) {
	text := strings.Repeat("the quick brown fox ", 50)
	for b.Loop() {
		CountWords(text)
	}
}
