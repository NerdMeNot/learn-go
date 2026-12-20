package pmap

import (
	"runtime"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// procs sets GOMAXPROCS for one test and puts it back afterwards.
func procs(t *testing.T, n int) {
	prev := runtime.GOMAXPROCS(n)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev) })
}

func TestOrder(t *testing.T) {
	procs(t, 4)
	in := make([]int, 100)
	for i := range in {
		in[i] = i
	}
	got := Map(in, strconv.Itoa)
	for i, s := range got {
		if s != strconv.Itoa(i) {
			t.Fatalf("got[%d] = %q, want %q: results must keep the items' order", i, s, strconv.Itoa(i))
		}
	}
}

func TestEmpty(t *testing.T) {
	got := Map([]int{}, func(int) int { return 0 })
	if got == nil || len(got) != 0 {
		t.Fatalf("Map of no items = %#v, want an empty, non-nil slice", got)
	}
}

func TestAtMostGOMAXPROCS(t *testing.T) {
	procs(t, 3)
	var now, most atomic.Int32
	Map(make([]int, 30), func(int) int {
		n := now.Add(1)
		for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
		}
		time.Sleep(5 * time.Millisecond) // long enough for the calls to overlap
		now.Add(-1)
		return 0
	})
	if m := most.Load(); m != 3 {
		t.Fatalf("at most %d calls ran at once; want exactly GOMAXPROCS = 3", m)
	}
}

func TestEveryItemOnce(t *testing.T) {
	procs(t, 4)
	var calls atomic.Int32
	got := Map([]string{"a", "b", "c", "d", "e"}, func(s string) string {
		calls.Add(1)
		return s + s
	})
	if want := []string{"aa", "bb", "cc", "dd", "ee"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if n := calls.Load(); n != 5 {
		t.Fatalf("f was called %d times for 5 items", n)
	}
}
