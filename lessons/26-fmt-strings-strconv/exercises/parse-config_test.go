package config

import (
	"maps"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		text string
		want map[string]string
	}{
		{"name = ana\nport=8080", map[string]string{"name": "ana", "port": "8080"}},
		{"# settings\n\n  host =  x.dev  \n", map[string]string{"host": "x.dev"}},
		{"url = https://x.dev/?a=1&b=2", map[string]string{"url": "https://x.dev/?a=1&b=2"}},
		{"empty =", map[string]string{"empty": ""}},
		{"", map[string]string{}},
	}
	for _, c := range cases {
		got, err := Parse(c.text)
		if err != nil {
			t.Errorf("Parse(%q): unexpected error %v", c.text, err)
			continue
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("Parse(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestParseEmptyIsUsable(t *testing.T) {
	got, _ := Parse("")
	if got == nil {
		t.Fatal(`Parse("") returned a nil map; return an empty one`)
	}
}

func TestParseMissingEquals(t *testing.T) {
	_, err := Parse("a = 1\n# note\nbroken line")
	if err == nil {
		t.Fatal("want an error for a line with no =")
	}
	if got, want := err.Error(), `line 3: missing "="`; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}
