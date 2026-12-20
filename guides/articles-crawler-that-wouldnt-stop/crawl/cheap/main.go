// How much does a goroutine cost on its own? Start 100,000 that do nothing but wait.
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	const n = 100_000
	block := make(chan struct{})
	var started sync.WaitGroup
	for range n {
		started.Add(1)
		go func() {
			started.Done()
			<-block // wait, doing nothing
		}()
	}
	started.Wait()
	runtime.ReadMemStats(&after)

	perG := (after.StackInuse - before.StackInuse) / n
	fmt.Println("goroutines:", runtime.NumGoroutine())
	fmt.Println("stack memory per goroutine:", perG, "bytes")
	fmt.Println("total stack for all of them:", (after.StackInuse-before.StackInuse)>>20, "MB")
	close(block)
}
