package tags

import (
	"strings"
	"testing"
	"unique"
)

func TestCount(t *testing.T) {
	got := Count([]string{"prod", "dev", "prod", strings.ToLower("PROD"), ""})
	if len(got) != 3 {
		t.Errorf("%d distinct keys, want 3 (prod, dev and the empty string)", len(got))
	}
	for value, want := range map[string]int{"prod": 3, "dev": 1, "": 1} {
		if n := got[unique.Make(value)]; n != want {
			t.Errorf("count of %q = %d, want %d", value, n, want)
		}
	}
	for h := range got {
		if h != unique.Make(h.Value()) {
			t.Errorf("key for %q is not the interned handle", h.Value())
		}
	}
}

func TestCountEmpty(t *testing.T) {
	if got := Count(nil); got == nil || len(got) != 0 {
		t.Errorf("Count(nil) = %v, want an empty, non-nil map", got)
	}
}
