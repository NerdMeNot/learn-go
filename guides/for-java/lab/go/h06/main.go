// The Java habit: many threads update one map (in Java, a ConcurrentHashMap).
package main

import (
	"fmt"
	"sync"
)

func main() {
	counts := map[int]int{}
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := range 100_000 {
				counts[(g+i)%10]++
			}
		})
	}
	wg.Wait()
	fmt.Println(len(counts), "keys")
}
