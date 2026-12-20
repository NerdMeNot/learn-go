// The TypeScript habit: concurrent tasks never run at the same moment,
// so count++ is safe.
package main

import (
	"fmt"
	"sync"
)

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100_000 {
				count++
			}
		})
	}
	wg.Wait()
	fmt.Println(count)
}
