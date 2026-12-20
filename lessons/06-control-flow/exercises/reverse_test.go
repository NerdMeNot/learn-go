package flow

import "testing"

func TestReverse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "olleh"},
		{"héllo", "olléh"}, // reversing bytes would break the é
		{"日本語", "語本日"},
		{"", ""},
		{"a", "a"},
		{"go 🙂!", "!🙂 og"},
	}
	for _, c := range cases {
		if got := Reverse(c.in); got != c.want {
			t.Errorf("Reverse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
