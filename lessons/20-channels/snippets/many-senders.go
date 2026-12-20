package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	results := make(chan string)

	var wg sync.WaitGroup
	for _, url := range []string{"a.example", "b.example", "c.example"} {
		wg.Go(func() {
			results <- "fetched " + url // several senders: none of them closes
		})
	}
	go func() {
		wg.Wait()      // once every sender has finished...
		close(results) // ...one goroutine closes, exactly once
	}()

	var got []string
	for r := range results {
		got = append(got, r)
	}
	slices.Sort(got) // the senders finish in any order; sort to print the same each run
	fmt.Println(got)
}
