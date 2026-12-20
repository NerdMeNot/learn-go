package span

import "testing"

func TestNewRange(t *testing.T) {
	for _, c := range []struct{ start, end, len int }{{2, 5, 3}, {5, 2, 3}, {4, 4, 0}, {-3, 0, 3}} {
		r := NewRange(c.start, c.end)
		if r.Start > r.End || r.Len() != c.len {
			t.Errorf("NewRange(%d, %d) = %+v, want Len %d with Start <= End", c.start, c.end, *r, c.len)
		}
	}
}

func TestNewRangeDoesNotAllocate(t *testing.T) {
	total := 0
	allocs := testing.AllocsPerRun(100, func() {
		total += NewRange(7, 3).Len()
	})
	if allocs != 0 {
		t.Errorf("a caller that only reads the Range allocates %v times per call, want 0", allocs)
	}
}
