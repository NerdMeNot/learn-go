package flow

import "testing"

func TestTally(t *testing.T) {
	cases := []struct {
		tokens []string
		want   int
	}{
		{[]string{"1", "2", "3"}, 6},
		{[]string{"1", "skip", "100", "2"}, 3},
		{[]string{"1", "2", "stop", "100"}, 3}, // a break that only leaves the switch gives 103
		{[]string{"stop", "5"}, 0},
		{[]string{"skip", "stop", "4"}, 4}, // the skipped "stop" does not stop
		{[]string{"-5", "5"}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := Tally(c.tokens); got != c.want {
			t.Errorf("Tally(%q) = %d, want %d", c.tokens, got, c.want)
		}
	}
}
