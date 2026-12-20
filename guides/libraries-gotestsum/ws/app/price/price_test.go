package price

import "testing"

func TestFormat(t *testing.T) {
	if got := Format(1250); got != "$12.50" {
		t.Errorf("Format(1250) = %q", got)
	}
}

func TestFormatSmall(t *testing.T) {
	if got := Format(5); got != "$0.05" {
		t.Errorf("Format(5) = %q", got)
	}
}
