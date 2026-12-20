package tally

import "testing"

func TestZeroValueCount(t *testing.T) {
	var tl Tally
	if got := tl.Count("go"); got != 0 {
		t.Errorf("zero Tally: Count = %d, want 0", got)
	}
}

func TestZeroValueAdd(t *testing.T) {
	var tl Tally
	tl.Add("go")
	tl.Add("go")
	tl.Add("rust")
	if tl.Count("go") != 2 || tl.Count("rust") != 1 || tl.Total() != 3 {
		t.Errorf("got go=%d rust=%d total=%d, want 2, 1, 3", tl.Count("go"), tl.Count("rust"), tl.Total())
	}
}

// A Tally inside another struct gets no constructor call either.
func TestAsField(t *testing.T) {
	var report struct {
		Title string
		Words Tally
	}
	report.Words.Add("")
	if report.Words.Count("") != 1 {
		t.Errorf(`Count("") = %d, want 1`, report.Words.Count(""))
	}
}
