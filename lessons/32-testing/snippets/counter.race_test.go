package counter

import (
	"sync"
	"testing"
)

func TestHits(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				c.Hit()
			}
		}()
	}
	wg.Wait()
	t.Log("hits:", c.Value())
}
