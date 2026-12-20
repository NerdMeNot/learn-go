package main

import "testing"

func TestSlug(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"simple", "Hello, World!", "hello-world"},
		{"extra spaces", "  Go   testing  ", "go-testing"},
		{"accents", "Café Crème", "café-crème"},
		{"empty", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Slug(c.in); got != c.want {
				t.Errorf("Slug(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
