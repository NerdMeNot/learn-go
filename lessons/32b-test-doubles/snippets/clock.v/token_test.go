package token

import (
	"testing"
	"time"
)

func TestTokenExpires(t *testing.T) {
	clock := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	iss := &Issuer{TTL: time.Hour, now: func() time.Time { return clock }} // a fake clock

	tok := iss.Issue()
	cases := []struct {
		after time.Duration
		valid bool
	}{
		{0, true},
		{59 * time.Minute, true},
		{time.Hour, false}, // the boundary: expired at exactly one hour
		{25 * time.Hour, false},
	}
	for _, c := range cases {
		clock = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC).Add(c.after) // move the clock
		got := iss.Valid(tok)
		if got != c.valid {
			t.Errorf("Valid after %v = %v, want %v", c.after, got, c.valid)
		}
		t.Logf("after %v: valid %v", c.after, got)
	}
}
