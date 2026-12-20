// What does New(0) give you? The size comes from an environment variable that may not be set.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gammazero/workerpool"
)

func main() {
	size, _ := strconv.Atoi(os.Getenv("POOL_SIZE")) // not set: 0

	pool := workerpool.New(size)
	fmt.Println("asked for", size, "workers, Size() says", pool.Size())

	var wg sync.WaitGroup
	var active, peak atomic.Int32
	for range 8 {
		wg.Add(1)
		pool.Do(func() {
			defer wg.Done()
			n := active.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(20 * time.Millisecond)
			active.Add(-1)
		})
	}
	wg.Wait()
	pool.StopWait()
	fmt.Println("most at once:", peak.Load())
}
