package main

import (
	"fmt"
	"reflect"
	"strings"
)

// words lowercases each word of s. A test checks it against the words it expects.
func words(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		out = append(out, strings.ToLower(w))
	}
	return out
}

func main() {
	cases := []struct {
		in   string
		want []string
	}{
		{"Go Test", []string{"go", "test"}},
		{"", []string{}}, // no words
	}
	for _, c := range cases {
		got := words(c.in)
		fmt.Printf("words(%q) = %q, want %q: same? %v\n", c.in, got, c.want, reflect.DeepEqual(got, c.want))
	}
}
