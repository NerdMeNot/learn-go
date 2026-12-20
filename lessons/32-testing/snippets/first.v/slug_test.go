package slug

import "testing"

func TestSlug(t *testing.T) {
	got := Slug("Go Testing")
	want := "go-testing"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}
