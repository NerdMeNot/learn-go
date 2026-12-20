// Acquire waits for room or for ctx; TryAcquire never waits. Waiters are
// served in order, so a large request holds back smaller ones behind it.
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/semaphore"
)

func main() {
	sem := semaphore.NewWeighted(10)
	ctx := context.Background()

	sem.Acquire(ctx, 6) // 6 of 10 in use, 4 free

	// 1. Waiting with a deadline: 8 units do not come free in 50ms.
	tctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	fmt.Println("Acquire(8) with a 50ms timeout:", sem.Acquire(tctx, 8))

	// 2. TryAcquire: 4 are free, so 2 succeeds at once.
	fmt.Println("TryAcquire(2) with 4 free:", sem.TryAcquire(2))
	sem.Release(2)

	// 3. Now a goroutine queues for 8 and waits.
	got := make(chan struct{})
	go func() {
		sem.Acquire(ctx, 8)
		close(got)
	}()
	time.Sleep(50 * time.Millisecond) // let it join the queue

	// 4 units are still free, but the waiter for 8 is first in line.
	fmt.Println("TryAcquire(2) with 4 free and a waiter for 8:", sem.TryAcquire(2))

	sem.Release(6)
	<-got
	fmt.Println("after Release(6) the waiter got its 8")
}
