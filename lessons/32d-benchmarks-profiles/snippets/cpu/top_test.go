package top

import (
	"strings"
	"testing"
)

var text = strings.Repeat("The quick brown fox jumps over the lazy dog, and the dog sleeps. ", 2000)

func BenchmarkTopWords(b *testing.B) {
	for b.Loop() {
		TopWords(text, 3)
	}
}
