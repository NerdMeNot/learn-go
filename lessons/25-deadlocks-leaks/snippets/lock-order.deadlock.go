package main

import (
	"fmt"
	"sync"
)

type Account struct {
	mu      sync.Mutex
	name    string
	balance int
}

// transfer locks from, then to.
func transfer(from, to *Account, n int, bothHoldOne *sync.WaitGroup) {
	from.mu.Lock()
	defer from.mu.Unlock()
	bothHoldOne.Done()
	bothHoldOne.Wait() // make sure the other transfer has its first lock too

	to.mu.Lock()
	defer to.mu.Unlock()
	from.balance -= n
	to.balance += n
}

func main() {
	a := &Account{name: "a", balance: 100}
	b := &Account{name: "b", balance: 100}

	var bothHoldOne, done sync.WaitGroup
	bothHoldOne.Add(2)
	done.Go(func() { transfer(a, b, 10, &bothHoldOne) }) // locks a, then wants b
	done.Go(func() { transfer(b, a, 20, &bothHoldOne) }) // locks b, then wants a
	done.Wait()
	fmt.Println(a.balance, b.balance)
}
