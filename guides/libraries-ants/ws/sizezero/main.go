// Twenty jobs and a pool size that comes from the environment.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panjf2000/ants/v2"
)

func main() {
	size, _ := strconv.Atoi(os.Getenv("POOL_SIZE")) // unset gives 0
	fmt.Println("POOL_SIZE =", size)

	pool, err := ants.NewPool(size)
	if err != nil {
		fmt.Println("NewPool:", err)
		return
	}
	defer pool.Release()
	fmt.Println("pool.Cap() =", pool.Cap())

	var wg sync.WaitGroup
	var active, peak atomic.Int32
	for range 20 {
		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			n := active.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(100 * time.Millisecond)
			active.Add(-1)
		})
		if err != nil {
			wg.Done()
		}
	}
	wg.Wait()
	fmt.Println("most at once:", peak.Load())
}
