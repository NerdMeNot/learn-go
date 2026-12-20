package text

import (
	"testing"
	"unicode/utf8"
)

func TestReverse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "olleh"},
		{"héllo", "olléh"},
		{"日本語", "語本日"},
		{"a", "a"},
		{"", ""},
	}
	for _, c := range cases {
		got := Reverse(c.in)
		if got != c.want {
			t.Errorf("Reverse(%q) = %q, want %q", c.in, got, c.want)
		}
		if !utf8.ValidString(got) {
			t.Errorf("Reverse(%q) is not valid UTF-8: % x", c.in, got)
		}
	}
}
