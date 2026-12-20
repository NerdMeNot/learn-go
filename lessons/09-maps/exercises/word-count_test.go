package words

import (
	"maps"
	"testing"
)

func TestCount(t *testing.T) {
	cases := []struct {
		text string
		want map[string]int
	}{
		{"the cat saw the dog", map[string]int{"the": 2, "cat": 1, "saw": 1, "dog": 1}},
		{"Go go GO", map[string]int{"go": 3}},
		{"  spaces\tand\nnewlines  ", map[string]int{"spaces": 1, "and": 1, "newlines": 1}},
		{"Été été", map[string]int{"été": 2}},
		{"", map[string]int{}},
	}
	for _, c := range cases {
		got := Count(c.text)
		if !maps.Equal(got, c.want) {
			t.Errorf("Count(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestCountEmptyIsUsable(t *testing.T) {
	got := Count("")
	if got == nil {
		t.Fatal("Count(\"\") returned a nil map: a caller that adds to it will panic")
	}
	got["new"] = 1 // must not panic
}
