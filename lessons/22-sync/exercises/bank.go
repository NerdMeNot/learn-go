package bank

import "sync"

// Account is a bank account. Every account has a different ID.
type Account struct {
	ID      int
	mu      sync.Mutex
	balance int
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Transfer moves n from one account to another, holding both locks so that no
// one sees the money in neither or both accounts. Transfers in opposite
// directions run at the same time, so the locks must always be taken in the
// same order: by ID, lower first.
func Transfer(from, to *Account, n int) {
	panic("TODO: pick first and second by ID, lock both (deferring the unlocks), then move n")
}
