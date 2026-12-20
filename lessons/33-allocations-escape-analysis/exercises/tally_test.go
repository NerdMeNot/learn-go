package tally

import "testing"

func TestAdd(t *testing.T) {
	tl := New("go", "café", "gopher")
	tl.Add([]byte("go go  gopher café golang"))
	tl.Add([]byte(""))
	tl.Add([]byte(" go "))
	for word, want := range map[string]int{"go": 3, "café": 1, "gopher": 1, "golang": 0} {
		if got := tl.Count(word); got != want {
			t.Errorf("Count(%q) = %d, want %d", word, got, want)
		}
	}
}

func TestAddAllocs(t *testing.T) {
	tl := New("go", "gopher")
	text := []byte("go gopher rust go zig gopher go")
	if n := testing.AllocsPerRun(100, func() { tl.Add(text) }); n != 0 {
		t.Errorf("Add made %v allocations per call, want 0", n)
	}
}
