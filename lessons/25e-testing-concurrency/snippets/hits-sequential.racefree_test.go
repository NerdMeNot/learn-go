package stats

import "testing"

func TestHits(t *testing.T) {
	var h Hits
	for range 100 {
		h.Add()
	}
	if got := h.Get(); got != 100 {
		t.Fatalf("Get = %d, want 100", got)
	}
}
