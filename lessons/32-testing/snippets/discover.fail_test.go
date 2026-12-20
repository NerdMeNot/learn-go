package text

import (
	"testing"
	"unicode/utf8"
)

func FuzzReverse(f *testing.F) {
	f.Add("hello") // a seed: run by every go test, and a starting point for -fuzz
	f.Fuzz(func(t *testing.T, s string) {
		r := Reverse(s)
		if utf8.ValidString(s) && !utf8.ValidString(r) {
			t.Errorf("Reverse(%q) = %q, not valid UTF-8", s, r)
		}
		if Reverse(r) != s {
			t.Errorf("Reverse twice gave %q, want %q", Reverse(r), s)
		}
	})
}
