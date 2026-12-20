package cart

import "testing"

func TestTotal(t *testing.T) {
	if got := Total(500, 250); got != 750 {
		t.Errorf("Total = %d, want 750", got)
	}
}

func TestPercentOff(t *testing.T) {
	if got := PercentOff(750, 10); got != 675 {
		t.Errorf("PercentOff(750, 10) = %d, want 675", got)
	}
}

func TestCoupons(t *testing.T) {
	t.Skip("coupons are not built yet")
}
