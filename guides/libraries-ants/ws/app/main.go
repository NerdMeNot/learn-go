// Ten jobs, a pool of three workers: how many run at once, and what Running() says afterwards.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panjf2000/ants/v2"
)

func main() {
	pool, err := ants.NewPool(3)
	if err != nil {
		panic(err)
	}
	defer pool.Release()

	var wg sync.WaitGroup
	var active, peak atomic.Int32
	squares := make([]int, 10)

	for i := range squares {
		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			n := active.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(50 * time.Millisecond) // pretend this is real work
			squares[i] = i * i
			active.Add(-1)
		})
		if err != nil {
			wg.Done() // never ran, so nobody else will call Done
			fmt.Println("submit:", err)
		}
	}
	wg.Wait()

	fmt.Println("results:", squares)
	fmt.Println("most at once:", peak.Load())
	fmt.Println("right after Wait: running =", pool.Running(), "free =", pool.Free())

	time.Sleep(2 * time.Second)
	fmt.Println("two seconds later: running =", pool.Running(), "free =", pool.Free())
}
