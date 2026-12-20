package main

import (
	"fmt"
	"strings"
	"testing"
)

var words = strings.Fields("the quick brown fox jumps over the lazy dog")

func plus() string {
	s := ""
	for _, w := range words {
		s += w + " " // a new string every time
	}
	return s
}

func builder() string {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w)
		b.WriteByte(' ')
	}
	return b.String() // no copy: the Builder's bytes become the string
}

func grown() string {
	size := 0
	for _, w := range words {
		size += len(w) + 1
	}
	var b strings.Builder
	b.Grow(size) // one allocation, of the right size
	for _, w := range words {
		b.WriteString(w)
		b.WriteByte(' ')
	}
	return b.String()
}

func main() {
	fmt.Println("join 9 words, allocations:")
	fmt.Println("  s += w:                ", testing.AllocsPerRun(100, func() { plus() }))
	fmt.Println("  strings.Builder:       ", testing.AllocsPerRun(100, func() { builder() }))
	fmt.Println("  strings.Builder + Grow:", testing.AllocsPerRun(100, func() { grown() }))
	fmt.Println("  strings.Join:          ", testing.AllocsPerRun(100, func() { strings.Join(words, " ") }))
}
