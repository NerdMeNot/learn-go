package double

import "testing"

func TestDouble(t *testing.T) {
	cases := []struct {
		name    string
		in, out int
	}{{"one", 1, 2}, {"two", 2, 4}, {"three", 3, 6}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel() // the subtests run after the loop has finished
			if got := Double(c.in); got != c.out {
				t.Errorf("Double(%d) = %d, want %d", c.in, got, c.out)
			}
		})
	}
}
