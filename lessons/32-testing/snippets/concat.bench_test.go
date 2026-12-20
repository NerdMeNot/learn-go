package concat

import (
	"strings"
	"testing"
)

var parts = strings.Split(strings.Repeat("word ", 100), " ")

func BenchmarkPlus(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Plus(parts)
	}
}

func BenchmarkBuilder(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Builder(parts)
	}
}
