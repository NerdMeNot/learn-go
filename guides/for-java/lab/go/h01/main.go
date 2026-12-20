// The Java habit: a field holds a map, and you add to it.
package main

import (
	"fmt"
	"strings"
)

type WordCount struct {
	counts map[string]int
}

func (wc *WordCount) Add(w string) { wc.counts[w]++ }

func main() {
	var wc WordCount
	fmt.Println("reading the nil map:", wc.counts["the"])
	for _, w := range strings.Fields("the cat the hat") {
		wc.Add(w)
	}
	fmt.Println(wc.counts["the"])
}
