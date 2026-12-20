package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

type Account struct {
	mu      sync.Mutex
	balance int
}

func transfer(from, to *Account, n int, bothHoldOne *sync.WaitGroup) {
	from.mu.Lock()
	defer from.mu.Unlock()
	bothHoldOne.Done()
	bothHoldOne.Wait()

	to.mu.Lock()
	defer to.mu.Unlock()
	from.balance -= n
	to.balance += n
}

func main() {
	a, b := &Account{balance: 100}, &Account{balance: 100}
	var bothHoldOne sync.WaitGroup
	bothHoldOne.Add(2)
	done := make(chan bool)
	go func() { transfer(a, b, 10, &bothHoldOne); done <- true }()
	go func() { transfer(b, a, 20, &bothHoldOne); done <- true }()

	select { // main has a timer pending, so the runtime reports nothing
	case <-done:
		fmt.Println("a transfer finished")
	case <-time.After(500 * time.Millisecond):
		fmt.Println("no transfer finished in 500ms")
	}
	fmt.Println("goroutines besides main:", runtime.NumGoroutine()-1)
}
