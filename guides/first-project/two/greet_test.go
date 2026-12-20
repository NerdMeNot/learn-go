package main

import "testing"

func TestGreeting(t *testing.T) {
	got := greeting("Gopher")
	want := "Hello, Gopher!"
	if got != want {
		t.Errorf("greeting(%q) = %q, want %q", "Gopher", got, want)
	}
}
