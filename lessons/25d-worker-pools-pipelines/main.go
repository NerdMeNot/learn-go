package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// parallelMap calls f on every item, at most limit calls at a time, and
// returns the results in the order of the items.
func parallelMap[T, U any](items []T, limit int, f func(T) U) []U {
	out := make([]U, len(items))
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, item := range items {
		slots <- struct{}{} // wait for a free slot before starting another call
		wg.Go(func() {
			defer func() { <-slots }()
			out[i] = f(item) // each goroutine writes only its own element
		})
	}
	wg.Wait()
	return out
}

func main() {
	var mu sync.Mutex
	running, most := 0, 0
	shout := func(word string) string {
		mu.Lock()
		running++
		most = max(most, running)
		mu.Unlock()

		time.Sleep(time.Duration(len(word)) * 10 * time.Millisecond) // the slow part

		mu.Lock()
		running--
		mu.Unlock()
		return strings.ToUpper(word)
	}

	words := []string{"pipelines", "go", "worker", "fan", "out", "in"}
	fmt.Println(parallelMap(words, 3, shout))
	fmt.Println("calls at once, at most:", most)
}
