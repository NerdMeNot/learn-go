package bank

import (
	"sync"
	"testing"
	"time"
)

func TestOneTransfer(t *testing.T) {
	a, b := &Account{ID: 1, balance: 100}, &Account{ID: 2, balance: 100}
	Transfer(a, b, 30)
	if a.Balance() != 70 || b.Balance() != 130 {
		t.Errorf("got a=%d b=%d, want 70 and 130", a.Balance(), b.Balance())
	}
}

func TestBothWaysAtOnce(t *testing.T) {
	a, b := &Account{ID: 1, balance: 1000}, &Account{ID: 2, balance: 1000}
	done := make(chan struct{})
	go func() {
		var wg sync.WaitGroup
		for range 2000 {
			wg.Go(func() { Transfer(a, b, 1) })
			wg.Go(func() { Transfer(b, a, 1) })
		}
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("transfers did not finish in 5s: the locks were taken in different orders and deadlocked")
	}
	if a.Balance() != 1000 || b.Balance() != 1000 {
		t.Errorf("got a=%d b=%d, want 1000 each", a.Balance(), b.Balance())
	}
}
