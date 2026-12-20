package escape

import "testing"

var kept []*Point

func TestAllocs(t *testing.T) {
	dropped := testing.AllocsPerRun(100, func() {
		NewPoint(1, 2)
	})
	t.Logf("result dropped: %v allocations per call", dropped)

	kept = make([]*Point, 0, 101)
	stored := testing.AllocsPerRun(100, func() {
		kept = append(kept, NewPoint(1, 2))
	})
	t.Logf("result kept:    %v allocations per call", stored)
}
