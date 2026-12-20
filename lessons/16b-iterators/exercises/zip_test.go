package zip

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
)

func pairs[A, B any](as []A, bs []B) []string {
	var out []string
	for a, b := range Zip(slices.Values(as), slices.Values(bs)) {
		out = append(out, fmt.Sprint(a, ":", b))
	}
	return out
}

func TestEqualLength(t *testing.T) {
	got := pairs([]string{"a", "b"}, []int{1, 2})
	if !slices.Equal(got, []string{"a:1", "b:2"}) {
		t.Errorf("got %v, want [a:1 b:2]", got)
	}
}

func TestShorterFirst(t *testing.T) {
	got := pairs([]string{"a"}, []int{1, 2, 3})
	if !slices.Equal(got, []string{"a:1"}) {
		t.Errorf("got %v, want [a:1]", got)
	}
}

func TestShorterSecond(t *testing.T) {
	got := pairs([]string{"a", "b", "c"}, []int{1})
	if !slices.Equal(got, []string{"a:1"}) {
		t.Errorf("got %v, want [a:1]", got)
	}
}

func TestEmpty(t *testing.T) {
	if got := pairs([]string{}, []int{1}); len(got) != 0 {
		t.Errorf("got %v, want []", got)
	}
}

func TestNoGoroutineLeftBehind(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 100 {
		for range Zip(slices.Values([]int{1, 2, 3}), slices.Values([]int{4, 5, 6})) {
			break
		}
	}
	if after := runtime.NumGoroutine(); after != before {
		t.Errorf("goroutines: %d before, %d after 100 loops that break: is stop called?", before, after)
	}
}
