package main

import (
	"fmt"
	"sync"
	"time"
)

func prepare(item string) string {
	time.Sleep(50 * time.Millisecond)
	return item + " is ready"
}

func main() {
	items := []string{"kettle", "toast", "egg"}
	done := make([]string, len(items)) // one slot for each goroutine

	var wg sync.WaitGroup
	for i, item := range items {
		wg.Go(func() {
			done[i] = prepare(item) // writes its own slot and no other
		})
	}
	wg.Wait()

	for _, line := range done {
		fmt.Println(line)
	}
}
