package avatar

import (
	"testing"
	"unicode/utf8"
)

func FuzzInitials(f *testing.F) {
	f.Add("Ada Lovelace")
	f.Fuzz(func(t *testing.T, name string) {
		got := Initials(name)
		if utf8.ValidString(name) && !utf8.ValidString(got) {
			t.Errorf("Initials(%q) = %q, which is not valid text", name, got)
		}
	})
}
