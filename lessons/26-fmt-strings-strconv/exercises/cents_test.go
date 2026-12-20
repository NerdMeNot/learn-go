package money

import (
	"fmt"
	"testing"
)

func TestString(t *testing.T) {
	cases := []struct {
		c    Cents
		want string
	}{
		{1205, "$12.05"},
		{5, "$0.05"},
		{0, "$0.00"},
		{100, "$1.00"},
		{-50, "-$0.50"},
		{-12345, "-$123.45"},
	}
	for _, c := range cases {
		if got := c.c.String(); got != c.want {
			t.Errorf("Cents(%d).String() = %q, want %q", int64(c.c), got, c.want)
		}
	}
}

func TestFmtUsesString(t *testing.T) {
	if got := fmt.Sprintf("total: %v", Cents(250)); got != "total: $2.50" {
		t.Errorf("Sprintf with %%v = %q, want %q", got, "total: $2.50")
	}
}
