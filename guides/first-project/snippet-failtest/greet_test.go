package main

import "testing"

func TestGreeting(t *testing.T) {
	got := greeting("Gopher")
	want := "Hello, Gopher" // no "!": this test is wrong on purpose
	if got != want {
		t.Errorf("greeting(%q) = %q, want %q", "Gopher", got, want)
	}
}
