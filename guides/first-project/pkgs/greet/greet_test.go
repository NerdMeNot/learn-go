package greet

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("Gopher"); got != "Hello, Gopher!" {
		t.Errorf("Hello(%q) = %q", "Gopher", got)
	}
}

func TestPunctuate(t *testing.T) {
	// A test in the same package can reach unexported names.
	if got := punctuate("hi"); got != "hi!" {
		t.Errorf("punctuate(%q) = %q", "hi", got)
	}
}
