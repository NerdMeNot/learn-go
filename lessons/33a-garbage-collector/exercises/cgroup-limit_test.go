package limit

import "testing"

func TestMemoryLimit(t *testing.T) {
	cases := []struct {
		in     string
		want   int64
		wantOK bool
	}{
		{"536870912\n", 483183820, true}, // 512 MiB, keep 10% back
		{"1073741824", 966367641, true},  // no newline
		{"max\n", 0, false},              // no limit set
		{"", 0, false},
		{"lots\n", 0, false},
		{"0\n", 0, false},
	}
	for _, c := range cases {
		got, ok := MemoryLimit(c.in, 0.1)
		if got != c.want || ok != c.wantOK {
			t.Errorf("MemoryLimit(%q, 0.1) = %d, %v; want %d, %v", c.in, got, ok, c.want, c.wantOK)
		}
	}
}
