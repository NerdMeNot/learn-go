package main

import (
	"strings"
	"testing"
)

var text = strings.Repeat("the quick brown fox jumps over the lazy dog\n", 100)

func BenchmarkCountFields(b *testing.B) {
	for b.Loop() {
		CountFields(text)
	}
}

func BenchmarkCountWords(b *testing.B) {
	for b.Loop() {
		CountWords(text)
	}
}
