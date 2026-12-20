package tags

import (
	"slices"
	"testing"
)

func TestUnique(t *testing.T) {
	cases := []struct {
		in, want []string
	}{
		{[]string{"go", "web", "go", "api", "web"}, []string{"api", "go", "web"}},
		{[]string{"b", "a", "b", "a"}, []string{"a", "b"}},
		{[]string{"Go", "go"}, []string{"Go", "go"}}, // case matters
		{[]string{"one"}, []string{"one"}},
		{nil, nil},
	}
	for _, c := range cases {
		in := slices.Clone(c.in)
		got := Unique(in)
		if !slices.Equal(got, c.want) {
			t.Errorf("Unique(%q) = %q, want %q", c.in, got, c.want)
		}
		if !slices.Equal(in, c.in) {
			t.Errorf("Unique changed its input: %q is now %q", c.in, in)
		}
	}
}
