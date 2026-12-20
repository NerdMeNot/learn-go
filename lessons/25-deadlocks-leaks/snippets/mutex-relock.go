package main

import (
	"fmt"
	"sync"
)

type Account struct {
	mu      sync.Mutex
	balance int
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func (a *Account) Withdraw(n int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.balance < n { // the field, not the locking method: the lock is already held
		return false
	}
	a.balance -= n
	return true
}

func main() {
	acc := &Account{balance: 100}
	fmt.Println("withdrew:", acc.Withdraw(30))
	fmt.Println("balance:", acc.Balance())
}
