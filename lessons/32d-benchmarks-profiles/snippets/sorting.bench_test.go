package sorting

import (
	"slices"
	"testing"
)

var input = Shuffled(1000)

// Sorting changes its input, so each pass needs a fresh copy. Here the copy is timed too.
func BenchmarkCopyAndSort(b *testing.B) {
	for b.Loop() {
		s := slices.Clone(input)
		slices.Sort(s)
	}
}

// Stopping the timer around the copy. StopTimer and StartTimer cost time themselves:
// each StopTimer reads the runtime's memory statistics.
func BenchmarkSortStopTimer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		s := slices.Clone(input)
		b.StartTimer()
		slices.Sort(s)
	}
}

// What the copy alone costs, to subtract from the first.
func BenchmarkCopyOnly(b *testing.B) {
	for b.Loop() {
		_ = slices.Clone(input)
	}
}
