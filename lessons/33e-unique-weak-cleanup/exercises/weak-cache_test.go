package cache

import (
	"runtime"
	"testing"
)

type Page struct {
	Key  string
	Body [8192]byte
}

func TestWeakCache(t *testing.T) {
	loads := 0
	c := New(func(key string) *Page { loads++; return &Page{Key: key} })

	p := c.Get("home")
	if q := c.Get("home"); q != p {
		t.Error("Get returned a different value while the first was still held")
	}
	if loads != 1 {
		t.Fatalf("loaded %d times while the value was held, want 1", loads)
	}
	if c.Get("about").Key != "about" {
		t.Error("Get(about) returned the wrong page")
	}
	runtime.KeepAlive(p)

	p = nil
	runtime.GC() // explicit, so the test does not depend on when the runtime collects
	if c.Get("home"); loads != 3 {
		t.Errorf("after the value was dropped and collected, loads = %d, want 3", loads)
	}
}
