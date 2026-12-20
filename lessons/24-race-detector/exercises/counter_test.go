package counter

import (
	"sync"
	"testing"
)

func TestZeroValueGet(t *testing.T) {
	var c Counter
	if got := c.Get("nobody"); got != 0 {
		t.Fatalf("Get on a new Counter = %d, want 0", got)
	}
}

func TestManyGoroutines(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 1000 {
				c.Inc("page")
				c.Inc("click")
				_ = c.Get("page") // readers at the same time as writers
			}
		})
	}
	wg.Wait()
	if got := c.Get("page"); got != 50_000 {
		t.Errorf(`Get("page") = %d, want 50000 (updates lost: is every access locked?)`, got)
	}
	if got := c.Get("click"); got != 50_000 {
		t.Errorf(`Get("click") = %d, want 50000`, got)
	}
}
