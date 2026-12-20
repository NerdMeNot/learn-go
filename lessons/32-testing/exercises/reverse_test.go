package text

import (
	"testing"
	"unicode/utf8"
)

func TestReverse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "olleh"},
		{"", ""},
		{"Hé!", "!éH"},
		{"日本語", "語本日"},
	}
	for _, c := range cases {
		got, err := Reverse(c.in)
		if err != nil {
			t.Errorf("Reverse(%q) error: %v", c.in, err)
		} else if got != c.want {
			t.Errorf("Reverse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func FuzzReverse(f *testing.F) {
	f.Add("hello")
	f.Add("ӄ")    // found by go test -fuzz against a version that reversed bytes
	f.Add("\xdc") // found by go test -fuzz against a version that reversed runes and ignored errors
	f.Fuzz(func(t *testing.T, s string) {
		r, err := Reverse(s)
		if err != nil {
			if utf8.ValidString(s) {
				t.Fatalf("Reverse(%q) failed on valid text: %v", s, err)
			}
			return
		}
		if !utf8.ValidString(r) {
			t.Errorf("Reverse(%q) = %q, not valid UTF-8", s, r)
		}
		if back, _ := Reverse(r); back != s {
			t.Errorf("Reverse twice gave %q, want %q", back, s)
		}
	})
}
