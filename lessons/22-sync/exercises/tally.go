package tally

import "sync"

// Tally counts votes per name. Its methods are called from many goroutines at
// once. The zero value is ready to use.
type Tally struct {
	mu    sync.Mutex
	votes map[string]int
}

// Vote adds one vote for name.
func (t *Tally) Vote(name string) {
	panic("TODO: lock t.mu (defer the unlock), make t.votes if it is nil, and add one")
}

// Votes returns the number of votes for name.
func (t *Tally) Votes(name string) int {
	panic("TODO: lock t.mu, defer the unlock, and read t.votes[name] (a nil map reads as 0)")
}
