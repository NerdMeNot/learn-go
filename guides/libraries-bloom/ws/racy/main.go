// Two goroutines add to the same filter, with no lock. For the race detector.
package main

import (
	"fmt"
	"sync"

	"github.com/bits-and-blooms/bloom/v3"
)

func main() {
	f := bloom.NewWithEstimates(1000, 0.01)
	var wg sync.WaitGroup
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				f.AddString(fmt.Sprint("worker-", w, "-item-", i))
			}
		}()
	}
	wg.Wait()
	fmt.Println("done")
}
