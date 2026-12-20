package stats

import (
	"sync"
	"testing"
)

func TestHitsConcurrent(t *testing.T) {
	var h Hits
	var wg sync.WaitGroup
	for range 4 { // as the server will: several handlers at once
		wg.Go(func() {
			for range 25 {
				h.Add()
			}
		})
	}
	wg.Wait()
	if got := h.Get(); got != 100 {
		t.Fatalf("Get = %d, want 100", got)
	}
}
