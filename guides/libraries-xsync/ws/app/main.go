// Eight goroutines count page hits at the same time, into one xsync.Map and one xsync.Counter.
package main

import (
	"fmt"
	"sync"

	"github.com/puzpuzpuz/xsync/v4"
)

func main() {
	pages := []string{"/", "/pricing", "/docs"}

	hits := xsync.NewMap[string, int]()
	total := xsync.NewCounter()

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 1000 {
				page := pages[i%len(pages)]
				hits.Compute(page, func(old int, _ bool) (int, xsync.ComputeOp) {
					return old + 1, xsync.UpdateOp
				})
				total.Inc()
			}
		})
	}
	wg.Wait()

	for _, page := range pages {
		n, _ := hits.Load(page)
		fmt.Printf("%-9s %d\n", page, n)
	}
	fmt.Println("total:   ", total.Value())
	fmt.Println("pages:   ", hits.Size())

	_, ok := hits.Load("/nope")
	fmt.Println("/nope found?", ok)
}
