package greet

import (
	"os"
	"strings"
	"testing"
)

// The test reads a file and an environment variable, so go test's cache has to notice both.
func TestHello(t *testing.T) {
	name := os.Getenv("GREET_NAME")
	if name == "" {
		name = "gopher"
	}
	want, err := os.ReadFile("testdata/prefix.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := Hello(name)
	if !strings.HasPrefix(got, strings.TrimSpace(string(want))) {
		t.Errorf("Hello(%q) = %q, want prefix %q", name, got, want)
	}
}
