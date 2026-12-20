package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// wordCount stands in for slow work, such as fetching a page over the network.
func wordCount(text string) int {
	time.Sleep(50 * time.Millisecond)
	return len(strings.Fields(text))
}

func main() {
	pages := []string{"go is fun", "goroutines are cheap", "a channel connects goroutines"}
	counts := make([]int, len(pages)) // one slot per goroutine: none writes another's

	var wg sync.WaitGroup
	for i, page := range pages {
		wg.Go(func() { // run this function in a new goroutine
			counts[i] = wordCount(page)
		})
	}
	wg.Wait() // block until every goroutine started with wg.Go has returned

	for i, n := range counts {
		fmt.Printf("page %d: %d words\n", i, n)
	}
}
