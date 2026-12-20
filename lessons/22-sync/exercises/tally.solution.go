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
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.votes == nil {
		t.votes = map[string]int{}
	}
	t.votes[name]++
}

// Votes returns the number of votes for name.
func (t *Tally) Votes(name string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.votes[name]
}
