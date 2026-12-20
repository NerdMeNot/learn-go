package slug

import "testing"

func TestSlug(t *testing.T) {
	got := Slug("Hello, World!")
	want := "hello-world"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}
