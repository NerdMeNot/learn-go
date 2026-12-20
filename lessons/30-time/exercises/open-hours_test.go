package shop

import (
	"testing"
	"time"
)

func TestIsOpen(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		// 28 November 2026 is a Saturday; Paris is UTC+1 in winter.
		{"Friday 08:59 Paris", time.Date(2026, 11, 27, 7, 59, 0, 0, time.UTC), false},
		{"Friday 09:00 Paris", time.Date(2026, 11, 27, 8, 0, 0, 0, time.UTC), true},
		{"Friday 17:29 Paris", time.Date(2026, 11, 27, 16, 29, 0, 0, time.UTC), true},
		{"Friday 17:30 Paris", time.Date(2026, 11, 27, 16, 30, 0, 0, time.UTC), false},
		{"Saturday noon Paris", time.Date(2026, 11, 28, 11, 0, 0, 0, time.UTC), false},
		{"Monday 00:30 Paris, still Sunday in UTC", time.Date(2026, 11, 29, 23, 30, 0, 0, time.UTC), false},
		{"Monday 10:00 Paris, written in New York time", time.Date(2026, 11, 30, 4, 0, 0, 0, ny), true},
		// In summer Paris is UTC+2.
		{"Wednesday 09:30 Paris in July", time.Date(2026, 7, 15, 7, 30, 0, 0, time.UTC), true},
		{"Wednesday 08:30 Paris in July", time.Date(2026, 7, 15, 6, 30, 0, 0, time.UTC), false},
	}
	for _, c := range cases {
		if got := IsOpen(c.at); got != c.want {
			t.Errorf("%s: IsOpen(%v) = %v, want %v", c.name, c.at, got, c.want)
		}
	}
}
