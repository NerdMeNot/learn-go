package text

import "testing"

func TestInitials(t *testing.T) {
	cases := []struct{ in, want string }{
		{"ada lovelace", "AL"},
		{"Grace Brewster Hopper", "GBH"},
		{"élodie žák", "ÉŽ"},
		{"  spaced   out  ", "SO"},
		{"", ""},
	}
	for _, c := range cases {
		if got := Initials(c.in); got != c.want {
			t.Errorf("Initials(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
