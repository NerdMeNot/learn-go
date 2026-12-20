package week

import "testing"

func TestName(t *testing.T) {
	cases := []struct {
		d    Weekday
		want string
	}{
		{Sunday, "Sunday"},
		{Wednesday, "Wednesday"},
		{Saturday, "Saturday"},
		{Weekday(7), "unknown"},
		{Weekday(-1), "unknown"},
	}
	for _, c := range cases {
		if got := Name(c.d); got != c.want {
			t.Errorf("Name(%d) = %q; want %q", int(c.d), got, c.want)
		}
	}
}
