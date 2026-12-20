package deadcode

import "testing"

var year = 2024

// The old style, result unused: the compiler may delete the call.
func BenchmarkIsLeapN(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsLeap(year)
	}
}

// The old style's fix: store each result where the compiler cannot ignore it.
var sink bool

func BenchmarkIsLeapNSink(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = IsLeap(year)
	}
}

// b.Loop keeps the call and its result alive by itself.
func BenchmarkIsLeapLoop(b *testing.B) {
	for b.Loop() {
		IsLeap(year)
	}
}
