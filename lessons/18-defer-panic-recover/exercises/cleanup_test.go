package cleanup

import (
	"slices"
	"testing"
)

func TestRunIsLastInFirstOut(t *testing.T) {
	var got []string
	var s Stack
	s.Add(func() { got = append(got, "close file") })
	s.Add(func() { got = append(got, "unlock") })
	s.Add(func() { got = append(got, "flush") })
	if n := s.Run(); n != 0 {
		t.Errorf("Run() = %d panics, want 0", n)
	}
	if want := []string{"flush", "unlock", "close file"}; !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestPanicDoesNotStopTheRest(t *testing.T) {
	var got []string
	var s Stack
	s.Add(func() { got = append(got, "first") })
	s.Add(func() { panic("boom") })
	s.Add(func() { var m map[string]int; m["x"] = 1 })
	s.Add(func() { got = append(got, "last") })
	if n := s.Run(); n != 2 {
		t.Errorf("Run() = %d panics, want 2", n)
	}
	if want := []string{"last", "first"}; !slices.Equal(got, want) {
		t.Errorf("ran %v, want %v: the functions around a panic must still run", got, want)
	}
}

func TestRunTwiceAndEmpty(t *testing.T) {
	var s Stack
	if n := s.Run(); n != 0 {
		t.Errorf("Run() on an empty stack = %d, want 0", n)
	}
	calls := 0
	s.Add(func() { calls++ })
	s.Run()
	s.Run()
	if calls != 1 {
		t.Errorf("a function ran %d times over two Runs, want 1", calls)
	}
}
