package main

import "testing"

func TestGreet(t *testing.T) {
	tests := []struct {
		name  string
		level Level
		want  string
	}{
		{"Ada", Calm, "Hello, Ada."},
		{"Ada", Warm, "Hello, Ada! Good to see you."},
		{"Ada", Loud, "HELLO, ADA!"},
	}
	for _, tt := range tests {
		if got := Greet(tt.name, tt.level); got != tt.want {
			t.Errorf("Greet(%q, %v) = %q, want %q", tt.name, tt.level, got, tt.want)
		}
	}
}

func TestParseLevel(t *testing.T) {
	for _, s := range []string{"calm", "warm", "loud"} {
		l, err := ParseLevel(s)
		if err != nil || l.String() != s {
			t.Errorf("ParseLevel(%q) = %v, %v", s, l, err)
		}
	}
	if _, err := ParseLevel("shouty"); err == nil {
		t.Error(`ParseLevel("shouty") succeeded`)
	}
}
