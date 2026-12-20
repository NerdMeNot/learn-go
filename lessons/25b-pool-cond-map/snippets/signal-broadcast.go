package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	round, waiting := 0, 0
	woke := make(chan bool)
	for range 3 {
		go func() {
			mu.Lock()
			waiting++
			for start := round; round == start; { // wait for the next round
				cond.Wait()
			}
			waiting--
			mu.Unlock()
			woke <- true
		}()
	}
	count := func() int { mu.Lock(); defer mu.Unlock(); return waiting }
	for count() < 3 { // until all three are waiting
	}

	mu.Lock()
	round++
	cond.Signal() // wakes one waiter
	mu.Unlock()
	<-woke
	fmt.Println("after Signal, still waiting:", count())

	cond.Broadcast() // wakes every waiter
	<-woke
	<-woke
	fmt.Println("after Broadcast, still waiting:", count())
}
