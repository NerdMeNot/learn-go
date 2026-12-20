package stats

import "testing"

func TestSum(t *testing.T) {
	if got := Sum([]float64{1, 2, 3}); got != 6 {
		t.Errorf("Sum = %v, want 6", got)
	}
}

func TestCountPrimes(t *testing.T) {
	if got := CountPrimes(50); got != 15 {
		t.Errorf("CountPrimes(50) = %d, want 15", got)
	}
}

// Mean and NewPoint have no test, so the coverage report shows them uncovered.

func BenchmarkCountPrimes(b *testing.B) {
	for b.Loop() {
		CountPrimes(20000)
	}
}
