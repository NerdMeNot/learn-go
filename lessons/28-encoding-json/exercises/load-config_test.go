package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	cases := []struct {
		in   string
		want Config
	}{
		{`{}`, Config{Host: "localhost", Port: 8080}},
		{`{"port": 9000}`, Config{Host: "localhost", Port: 9000}},
		{`{"host": "example.com", "port": 443}`, Config{Host: "example.com", Port: 443}},
		{`{"port": 0}`, Config{Host: "localhost", Port: 0}},
	}
	for _, c := range cases {
		got, err := Load(strings.NewReader(c.in))
		if err != nil {
			t.Errorf("Load(%s): unexpected error %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("Load(%s) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

func TestLoadRejects(t *testing.T) {
	for _, in := range []string{
		`{"prot": 9000}`,   // a typo
		`{"port": "9000"}`, // a string, not a number
		`{"port": 9000,}`,  // not JSON
		``,                 // nothing at all
	} {
		if _, err := Load(strings.NewReader(in)); err == nil {
			t.Errorf("Load(%q) returned no error", in)
		}
	}
}
