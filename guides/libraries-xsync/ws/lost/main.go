// Count with Load then Store, and count with Compute, from eight goroutines.
package main

import (
	"fmt"
	"sync"

	"github.com/puzpuzpuz/xsync/v4"
)

func main() {
	const workers, each = 8, 1000

	loadStore := xsync.NewMap[string, int]()
	compute := xsync.NewMap[string, int]()

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range each {
				n, _ := loadStore.Load("hits")
				loadStore.Store("hits", n+1)

				compute.Compute("hits", func(old int, _ bool) (int, xsync.ComputeOp) {
					return old + 1, xsync.UpdateOp
				})
			}
		})
	}
	wg.Wait()

	a, _ := loadStore.Load("hits")
	b, _ := compute.Load("hits")
	fmt.Println("should be:      ", workers*each)
	fmt.Println("Load then Store:", a)
	fmt.Println("Compute:        ", b)
}
