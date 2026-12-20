package cost

import "testing"

var sink int

func BenchmarkSlice(b *testing.B) {
	for b.Loop() {
		total := 0
		for _, v := range Slice() {
			total += v
		}
		sink = total
	}
}

func BenchmarkSeq(b *testing.B) {
	for b.Loop() {
		total := 0
		for v := range Seq() {
			total += v
		}
		sink = total
	}
}

func BenchmarkChan(b *testing.B) {
	for b.Loop() {
		total := 0
		for v := range Chan() {
			total += v
		}
		sink = total
	}
}

func BenchmarkBufferedChan(b *testing.B) {
	for b.Loop() {
		total := 0
		for v := range BufferedChan() {
			total += v
		}
		sink = total
	}
}
