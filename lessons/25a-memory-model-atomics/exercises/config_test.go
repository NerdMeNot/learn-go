package config

import (
	"sync"
	"testing"
)

func TestUpdate(t *testing.T) {
	h := NewHolder(Config{Version: 1, Name: "a"})
	h.Update(func(c Config) Config { c.Name = "b"; return c })
	if got := *h.Load(); got != (Config{Version: 1, Name: "b"}) {
		t.Errorf("after one Update: %+v", got)
	}
}

func TestPublishedNeverChanges(t *testing.T) {
	h := NewHolder(Config{Version: 1, Name: "a"})
	before := h.Load()
	h.Update(func(c Config) Config { c.Version++; return c })
	if before.Version != 1 {
		t.Errorf("a Config a reader already had changed to version %d", before.Version)
	}
}

func TestConcurrentUpdates(t *testing.T) {
	h := NewHolder(Config{})
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 50 {
		wg.Go(func() {
			<-start
			for range 20 {
				h.Update(func(c Config) Config { c.Version++; return c })
			}
		})
	}
	close(start)
	wg.Wait()
	if v := h.Load().Version; v != 1000 {
		t.Errorf("50 goroutines x 20 updates: Version = %d, want 1000 (updates were lost)", v)
	}
}
