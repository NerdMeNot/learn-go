package main

import (
	"fmt"
	"strings"
	"testing"
)

func main() {
	text := strings.Repeat("the quick brown fox ", 100)
	r := testing.Benchmark(func(b *testing.B) {
		words := 0
		for b.Loop() {
			words = len(strings.Fields(text))
		}
		b.ReportMetric(words, "words/op")
	})
	fmt.Println(r)
}
