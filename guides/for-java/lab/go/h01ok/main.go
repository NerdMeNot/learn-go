// The Go way: a constructor makes the map (or Add makes it on first use).
package main

import (
	"fmt"
	"strings"
)

type WordCount struct {
	counts map[string]int
}

func NewWordCount() *WordCount {
	return &WordCount{counts: map[string]int{}}
}

func (wc *WordCount) Add(w string) { wc.counts[w]++ }

func main() {
	wc := NewWordCount()
	for _, w := range strings.Fields("the cat the hat") {
		wc.Add(w)
	}
	fmt.Println(wc.counts["the"])
}
