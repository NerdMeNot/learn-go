package notes

import "testing"

func TestTitle(t *testing.T) {
	if got := Title("  Shopping \nmilk\neggs"); got != "Shopping" {
		t.Errorf("Title = %q, want %q", got, "Shopping")
	}
}
