package parse

import "testing"

func TestWords(t *testing.T) {
	if got := len(Words("a b c")); got != 3 {
		t.Errorf("Words: got %d words, want 3", got)
	}
}

// Lower case after Test: not a test name.
func Testempty(t *testing.T) {
	t.Fatal("this never runs")
}
