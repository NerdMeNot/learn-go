package stamps

import (
	"testing"
	"time"
)

func TestParseStamp(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time // in UTC
	}{
		{"28/11/2026 15:30", time.Date(2026, 11, 28, 14, 30, 0, 0, time.UTC)}, // winter: UTC+1
		{"03/07/2026 09:05", time.Date(2026, 7, 3, 7, 5, 0, 0, time.UTC)},     // 3 July, summer: UTC+2
		{"01/02/2026 00:00", time.Date(2026, 1, 31, 23, 0, 0, 0, time.UTC)},   // 1 February
	}
	for _, c := range cases {
		got, err := ParseStamp(c.in)
		if err != nil {
			t.Errorf("ParseStamp(%q) error: %v", c.in, err)
			continue
		}
		if !got.Equal(c.want) {
			t.Errorf("ParseStamp(%q) = %v, want %v", c.in, got.UTC(), c.want)
		}
		if name, _ := got.Zone(); name != "CET" && name != "CEST" {
			t.Errorf("ParseStamp(%q) is in zone %s, want Paris time (CET or CEST)", c.in, name)
		}
	}
	for _, bad := range []string{"2026-11-28 15:30", "28/11/2026", "31/02/2026 10:00", ""} {
		if got, err := ParseStamp(bad); err == nil {
			t.Errorf("ParseStamp(%q) = %v, want an error", bad, got)
		}
	}
}
