// The same work three ways, from as many goroutines as the machine has CPUs:
// a shared counter, and a map that is read 95% of the time.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/puzpuzpuz/xsync/v4"
)

const (
	opsPerWorker = 2_000_000
	keys         = 1024
)

// race starts one goroutine per CPU, each doing opsPerWorker calls to op, and times the lot.
func race(name string, op func(i int)) {
	workers := runtime.NumCPU()
	var wg sync.WaitGroup
	start := time.Now()
	for range workers {
		wg.Go(func() {
			for i := range opsPerWorker {
				op(i)
			}
		})
	}
	wg.Wait()
	fmt.Printf("  %-26s %6d ms\n", name, time.Since(start).Milliseconds())
}

func main() {
	fmt.Printf("%d CPUs, %d goroutines, %d operations each\n\n", runtime.NumCPU(), runtime.NumCPU(), opsPerWorker)

	fmt.Println("counting:")
	var mu sync.Mutex
	n := 0
	race("sync.Mutex and an int", func(int) {
		mu.Lock()
		n++
		mu.Unlock()
	})
	var a atomic.Int64
	race("atomic.Int64", func(int) { a.Add(1) })
	c := xsync.NewCounter()
	race("xsync.Counter", func(int) { c.Inc() })

	fmt.Println("\na map, 95% reads and 5% writes:")
	plain := map[int]int{}
	var rw sync.RWMutex
	var sm sync.Map
	xm := xsync.NewMap[int, int]()
	for k := range keys {
		plain[k] = k
		sm.Store(k, k)
		xm.Store(k, k)
	}
	race("map and sync.RWMutex", func(i int) {
		k := i * 7 % keys
		if i%20 == 0 {
			rw.Lock()
			plain[k] = i
			rw.Unlock()
			return
		}
		rw.RLock()
		_ = plain[k]
		rw.RUnlock()
	})
	race("sync.Map", func(i int) {
		k := i * 7 % keys
		if i%20 == 0 {
			sm.Store(k, i)
			return
		}
		sm.Load(k)
	})
	race("xsync.Map", func(i int) {
		k := i * 7 % keys
		if i%20 == 0 {
			xm.Store(k, i)
			return
		}
		xm.Load(k)
	})
}
