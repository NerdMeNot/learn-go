package store

import "testing"

func TestPutGet(t *testing.T) {
	s := New()
	s.Put("todo", "write tests")
	if got, ok := s.Get("todo"); !ok || got != "write tests" {
		t.Errorf(`Get("todo") = %q, %v; want "write tests", true`, got, ok)
	}
}
