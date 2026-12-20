// The Go way: a WaitGroup (or channels) to wait, and an order you choose.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	results := make([]string, 3)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			time.Sleep(100 * time.Millisecond)
			results[i] = fmt.Sprint("worker ", i, " done")
		})
	}
	fmt.Println("started 3 workers")
	wg.Wait()
	for _, r := range results {
		fmt.Println(r)
	}
}
