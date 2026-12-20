package calc

import "testing"

func checkNoHelper(t *testing.T, got, want int) {
	if got != want {
		t.Errorf("got %d, want %d", got, want) // reported as this line
	}
}

func checkHelper(t *testing.T, got, want int) {
	t.Helper() // failures are reported at the caller's line instead
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestWithoutHelper(t *testing.T) {
	checkNoHelper(t, Add(1, 2), 3)
	checkNoHelper(t, Add(2, 2), 4)
}

func TestWithHelper(t *testing.T) {
	checkHelper(t, Add(1, 2), 3)
	checkHelper(t, Add(2, 2), 4)
}
