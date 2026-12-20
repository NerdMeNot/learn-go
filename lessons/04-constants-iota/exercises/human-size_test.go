package size

import "testing"

func TestHuman(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1 << 20, "1.0 MB"},
		{5 << 30, "5.0 GB"},
		{3 << 40, "3072.0 GB"},
	}
	for _, c := range cases {
		if got := Human(c.n); got != c.want {
			t.Errorf("Human(%d) = %q; want %q", c.n, got, c.want)
		}
	}
}
