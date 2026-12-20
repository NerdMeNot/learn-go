package shop_test

import (
	"testing"

	"example.com/shop"
)

func TestDiscount(t *testing.T) {
	cases := []struct {
		code string
		want int
	}{
		{"TEN", 10},
		{"HALF", 50},
		{"", 0},
		{"ten", 0}, // codes are case-sensitive
	}
	for _, c := range cases {
		if got := shop.Discount(c.code); got != c.want {
			t.Errorf("Discount(%q) = %d, want %d", c.code, got, c.want)
		}
	}
}
