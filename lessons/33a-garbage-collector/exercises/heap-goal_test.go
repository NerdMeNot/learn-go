package goal

import (
	"math"
	"testing"
)

const MiB = 1 << 20

func TestHeapGoal(t *testing.T) {
	cases := []struct {
		name        string
		live, roots uint64
		gogc        int
		want        uint64
	}{
		{"GOGC=100 doubles the live heap", 100 * MiB, 0, 100, 200 * MiB},
		{"roots count toward the growth", 100 * MiB, 10 * MiB, 100, 210 * MiB},
		{"GOGC=50", 100 * MiB, 0, 50, 150 * MiB},
		{"GOGC=400", 20 * MiB, 0, 400, 100 * MiB},
		{"a tiny heap gets the 4 MiB minimum", 1 * MiB, 0, 100, 4 * MiB},
		{"the minimum scales with GOGC", 1 * MiB, 0, 200, 8 * MiB},
		{"GOGC=0 collects all the time", 30 * MiB, 5 * MiB, 0, 30 * MiB},
		{"GOGC=off", 100 * MiB, 0, -1, math.MaxUint64},
	}
	for _, c := range cases {
		if got := HeapGoal(c.live, c.roots, c.gogc); got != c.want {
			t.Errorf("%s: HeapGoal(%d MiB, %d MiB, %d) = %d MiB, want %d MiB",
				c.name, c.live/MiB, c.roots/MiB, c.gogc, got/MiB, c.want/MiB)
		}
	}
}
