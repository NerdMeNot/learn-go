package main

import (
	"fmt"
	"strings"
	"sync"
)

// words is package-level state, filled in on first use.
var words map[string]bool

func isWord(w string) bool {
	if words == nil { // two goroutines can both see nil here
		words = map[string]bool{}
		for _, x := range strings.Fields("go is fun") {
			words[x] = true
		}
	}
	return words[w]
}

func main() {
	var wg sync.WaitGroup
	for _, w := range []string{"go", "fun"} {
		wg.Go(func() { isWord(w) })
	}
	wg.Wait()
	fmt.Println("is a word:", isWord("go"))
}
