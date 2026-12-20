package mapall

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMapAllKeepsOrder(t *testing.T) {
	items := []string{"go", "is", "fün"}
	got := MapAll(items, strings.ToUpper)
	want := []string{"GO", "IS", "FÜN"}
	if len(got) != len(want) {
		t.Fatalf("MapAll returned %d results; want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("result %d = %q; want %q", i, got[i], want[i])
		}
	}
}

func TestMapAllWaitsForEveryCall(t *testing.T) {
	var calls atomic.Int32
	slow := func(s string) string {
		time.Sleep(20 * time.Millisecond)
		calls.Add(1)
		return s
	}
	MapAll([]string{"a", "b", "c", "d"}, slow)
	if n := calls.Load(); n != 4 {
		t.Errorf("MapAll returned after %d of 4 calls had finished", n)
	}
}

func TestMapAllRunsConcurrently(t *testing.T) {
	slow := func(s string) string { time.Sleep(100 * time.Millisecond); return s }
	start := time.Now()
	MapAll([]string{"a", "b", "c", "d", "e"}, slow)
	if d := time.Since(start); d > 400*time.Millisecond {
		t.Errorf("5 calls of 100ms took %v: they ran one after another", d)
	}
}

func TestMapAllEmpty(t *testing.T) {
	got := MapAll(nil, strings.ToUpper)
	if got == nil || len(got) != 0 {
		t.Errorf("MapAll(nil) = %#v; want an empty, non-nil slice", got)
	}
}
