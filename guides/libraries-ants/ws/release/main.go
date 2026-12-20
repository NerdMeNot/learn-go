// Release against ReleaseTimeout: which one waits for the work that is still running?
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/panjf2000/ants/v2"
)

// start submits six 200ms jobs to a pool of three. Each job adds one to finished.
func start(pool *ants.Pool, finished *atomic.Int32) {
	for range 6 {
		err := pool.Submit(func() {
			time.Sleep(200 * time.Millisecond)
			finished.Add(1)
		})
		if err != nil {
			fmt.Println("submit:", err)
		}
	}
}

func main() {
	var first, second atomic.Int32

	pool, err := ants.NewPool(3)
	if err != nil {
		panic(err)
	}
	start(pool, &first)
	pool.Release()
	fmt.Println("after Release:        finished =", first.Load(), "of 6")
	fmt.Println("submit to a released pool:", pool.Submit(func() {}))

	pool, err = ants.NewPool(3)
	if err != nil {
		panic(err)
	}
	start(pool, &second)
	err = pool.ReleaseTimeout(5 * time.Second)
	fmt.Println("after ReleaseTimeout: finished =", second.Load(), "of 6, error:", err)
}
