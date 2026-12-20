package list

import (
	"strings"
	"testing"
)

var names = strings.Fields("milk eggs bread tea rice beans salt soap")

func BenchmarkPlus(b *testing.B) {
	for b.Loop() {
		Plus(names)
	}
}

func BenchmarkJoin(b *testing.B) {
	for b.Loop() {
		strings.Join(names, ", ")
	}
}
