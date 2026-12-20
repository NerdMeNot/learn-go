package queue

import (
	"sync"
	"testing"
)

func TestPushFromManyGoroutines(t *testing.T) {
	var q Queue
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 20_000 {
				q.Push(i)
			}
		})
	}
	wg.Wait()
	if q.Len() != 8*20_000 {
		t.Fatalf("Len = %d", q.Len())
	}
}
