package generic

import "testing"

func TestSetStrings(t *testing.T) {
	s := NewSet("go", "rust", "go")
	if s.Len() != 2 {
		t.Errorf("Len() = %d, want 2 (\"go\" was added twice)", s.Len())
	}
	if !s.Has("go") || !s.Has("rust") {
		t.Error("Has should find both values")
	}
	if s.Has("Go") {
		t.Error(`Has("Go") = true, but only "go" was added`)
	}
}

func TestSetStructKeys(t *testing.T) {
	type cell struct{ row, col int }
	s := NewSet(cell{0, 0})
	s.Add(cell{1, 2})
	s.Add(cell{1, 2})
	if s.Len() != 2 || !s.Has(cell{1, 2}) || s.Has(cell{2, 1}) {
		t.Errorf("struct values: Len() = %d, Has({1 2}) = %v, Has({2 1}) = %v", s.Len(), s.Has(cell{1, 2}), s.Has(cell{2, 1}))
	}
}

func TestEmptySetIsUsable(t *testing.T) {
	s := NewSet[int]()
	if s.Len() != 0 || s.Has(0) {
		t.Error("an empty set should have nothing in it, not even the zero value")
	}
	s.Add(0) // must not panic
	if !s.Has(0) {
		t.Error("after Add(0), Has(0) should be true")
	}
}
