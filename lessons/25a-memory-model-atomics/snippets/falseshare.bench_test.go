package counters // benchmarks: the numbers change with the machine and the run

import (
	"sync/atomic"
	"testing"
)

// Every goroutine adds to its own counter: no counter is shared, only cache lines.
func run(b *testing.B, add func(i int)) {
	var next atomic.Int64
	b.RunParallel(func(pb *testing.PB) {
		i := int(next.Add(1)-1) % 4
		for pb.Next() {
			add(i)
		}
	})
}

func BenchmarkPacked(b *testing.B) {
	var c Packed
	run(b, func(i int) { c.n[i].Add(1) })
}

func BenchmarkPadded64(b *testing.B) {
	var c Padded64
	run(b, func(i int) { c.n[i].Add(1) })
}

func BenchmarkPadded128(b *testing.B) {
	var c Padded128
	run(b, func(i int) { c.n[i].Add(1) })
}
