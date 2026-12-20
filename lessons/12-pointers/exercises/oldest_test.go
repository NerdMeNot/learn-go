package people

import "testing"

func TestOldest(t *testing.T) {
	ps := []Person{{"ana", 30}, {"bo", 41}, {"cy", 25}}
	got := Oldest(ps)
	if got == nil || got.Name != "bo" {
		t.Fatalf("Oldest = %v, want bo", got)
	}
}

func TestPointsIntoTheSlice(t *testing.T) {
	ps := []Person{{"ana", 30}, {"bo", 41}}
	Oldest(ps).Age++
	if ps[1].Age != 42 {
		t.Errorf("after Oldest(ps).Age++, ps[1].Age = %d, want 42 (is the pointer to a copy?)", ps[1].Age)
	}
}

func TestTie(t *testing.T) {
	ps := []Person{{"ana", 30}, {"bo", 30}}
	if got := Oldest(ps); got != &ps[0] {
		t.Errorf("on a tie, Oldest should point at the first person, ps[0]")
	}
}

func TestEmpty(t *testing.T) {
	if got := Oldest(nil); got != nil {
		t.Errorf("Oldest(nil) = %v, want nil", got)
	}
}
