package grade

import "testing"

func TestLetter(t *testing.T) {
	for score, want := range map[int]string{95: "A", 80: "B", 10: "F"} {
		if got := Letter(score); got != want {
			t.Errorf("Letter(%d) = %q, want %q", score, got, want)
		}
	}
}
