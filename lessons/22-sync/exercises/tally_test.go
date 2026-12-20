package tally

import (
	"sync"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var tl Tally
	if got := tl.Votes("ana"); got != 0 {
		t.Errorf("Votes on an empty Tally = %d, want 0", got)
	}
	tl.Vote("ana")
	if got := tl.Votes("ana"); got != 1 {
		t.Errorf("after one vote, Votes = %d, want 1", got)
	}
}

func TestManyGoroutines(t *testing.T) {
	var tl Tally
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 500 {
				tl.Vote("ana")
				tl.Vote("bo")
				_ = tl.Votes("ana") // readers at the same time as writers
			}
		})
	}
	wg.Wait()
	if a, b := tl.Votes("ana"), tl.Votes("bo"); a != 4000 || b != 4000 {
		t.Errorf("got ana=%d bo=%d, want 4000 each", a, b)
	}
}
