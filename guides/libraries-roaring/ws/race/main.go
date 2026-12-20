// A copy-on-write bitmap that several goroutines only "read" with Clone. Run it with -race.
package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/RoaringBitmap/roaring/v2"
)

func main() {
	rb := roaring.New()
	rb.AddRange(0, 1_000_000)
	rb.SetCopyOnWrite(os.Args[1] == "clone")

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				if os.Args[1] == "clone" {
					_ = rb.Clone().GetCardinality()
				} else {
					_ = rb.Contains(500_000)
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("done:", os.Args[1])
}
