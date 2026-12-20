package shop // white-box: the same package, so unexported names are in scope

import "testing"

func TestDiscount(t *testing.T) {
	if got := discount("HALF"); got != 50 {
		t.Errorf(`discount("HALF") = %d, want 50`, got)
	}
}
