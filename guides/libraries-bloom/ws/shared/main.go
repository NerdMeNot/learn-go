// Eight goroutines add 50,000 keys each to one filter. Afterwards every key should be found.
package main

import (
	"fmt"
	"sync"

	"github.com/bits-and-blooms/bloom/v3"
)

const (
	workers = 8
	each    = 50_000
)

func key(w, i int) string {
	return fmt.Sprintf("worker-%d-item-%d", w, i)
}

func fill(withLock bool) int {
	f := bloom.NewWithEstimates(workers*each, 0.01)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				k := key(w, i)
				if withLock {
					mu.Lock()
					f.AddString(k)
					mu.Unlock()
				} else {
					f.AddString(k)
				}
			}
		}()
	}
	wg.Wait()

	missing := 0
	for w := 0; w < workers; w++ {
		for i := 0; i < each; i++ {
			if !f.TestString(key(w, i)) {
				missing++
			}
		}
	}
	return missing
}

func main() {
	total := workers * each
	fmt.Printf("keys added: %d\n", total)
	fmt.Printf("added without a lock, then not found: %d\n", fill(false))
	fmt.Printf("added under a mutex, then not found:  %d\n", fill(true))
}
