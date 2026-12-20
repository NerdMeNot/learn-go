package main

import (
	"fmt"
	"strings"
	"sync"
)

// words builds the set once, on first use, however many goroutines ask.
var words = sync.OnceValue(func() map[string]bool {
	set := map[string]bool{}
	for _, x := range strings.Fields("go is fun") {
		set[x] = true
	}
	return set
})

func isWord(w string) bool { return words()[w] }

func main() {
	var wg sync.WaitGroup
	for _, w := range []string{"go", "fun"} {
		wg.Go(func() { isWord(w) })
	}
	wg.Wait()
	fmt.Println("is a word:", isWord("go"))
}
