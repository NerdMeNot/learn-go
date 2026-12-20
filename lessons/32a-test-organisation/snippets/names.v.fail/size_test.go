package size

import "testing"

var cases = []struct {
	name string
	in   string
	want int
}{
	{"kilobytes", "10KB", 10240},
	{"lower case", "10kb", 10240},
	{"lower case", "3mb", 3145728}, // the same name again
	{"no unit", "512", 512},
}

// A message that says nothing: which input? which check?
func TestParseVague(t *testing.T) {
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil || got != c.want {
			t.Error("wrong result")
		}
	}
}

// The Go convention: Func(input) = got, want want, one subtest per case.
func TestParse(t *testing.T) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Parse(c.in)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", c.in, err)
			}
			if got != c.want {
				t.Errorf("Parse(%q) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}
