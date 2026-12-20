package slicing

import (
	"slices"
	"testing"
)

func TestRemoveAt(t *testing.T) {
	cases := []struct {
		s    []string
		i    int
		want []string
	}{
		{[]string{"a", "b", "c", "d"}, 1, []string{"a", "c", "d"}},
		{[]string{"a", "b", "c"}, 0, []string{"b", "c"}},
		{[]string{"a", "b", "c"}, 2, []string{"a", "b"}},
		{[]string{"a"}, 0, []string{}},
		{[]string{"a", "b"}, 5, []string{"a", "b"}},
		{[]string{"a", "b"}, -1, []string{"a", "b"}},
	}
	for _, c := range cases {
		before := slices.Clone(c.s)
		got := RemoveAt(c.s, c.i)
		if !slices.Equal(got, c.want) {
			t.Errorf("RemoveAt(%q, %d) = %q, want %q", before, c.i, got, c.want)
		}
		if !slices.Equal(c.s, before) {
			t.Errorf("RemoveAt(%q, %d) changed its argument to %q", before, c.i, c.s)
		}
	}
}
