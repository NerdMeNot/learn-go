package setup

import "testing"

var setupsN, setupsLoop int

func BenchmarkHasN(b *testing.B) {
	setupsN++
	table := Table(1_000_000)
	b.ResetTimer() // forget the setup's time and allocations
	for i := 0; i < b.N; i++ {
		Has(table, i)
	}
	b.Logf("b.N = %d: setup has run %d time(s)", b.N, setupsN)
}

func BenchmarkHasLoop(b *testing.B) {
	setupsLoop++
	table := Table(1_000_000)
	i := 0
	for b.Loop() { // the first call to b.Loop resets the timer
		Has(table, i)
		i++
	}
	b.Logf("b.N = %d: setup has run %d time(s)", b.N, setupsLoop)
}
