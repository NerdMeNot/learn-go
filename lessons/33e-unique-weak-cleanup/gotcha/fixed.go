package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"weak"
)

type Handle struct {
	name string
	buf  [64]byte
}

// Registry knows every open handle, for a debug page, and counts the ones cleaned up.
// It holds weak pointers, so being listed does not keep a handle alive.
type Registry struct {
	mu      sync.Mutex
	open    map[weak.Pointer[Handle]]string
	cleaned int
}

type entry struct {
	r   *Registry
	key weak.Pointer[Handle] // a weak pointer: reaching it does not reach the Handle
}

func (r *Registry) Open(name string) *Handle {
	h := &Handle{name: name}
	key := weak.Make(h)
	r.mu.Lock()
	r.open[key] = name
	r.mu.Unlock()
	runtime.AddCleanup(h, func(e entry) {
		e.r.mu.Lock()
		delete(e.r.open, e.key)
		e.r.cleaned++
		e.r.mu.Unlock()
	}, entry{r, key})
	return h
}

func (r *Registry) report() (cleaned, open int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cleaned, len(r.open)
}

func main() {
	r := &Registry{open: map[weak.Pointer[Handle]]string{}}
	for _, name := range []string{"a", "b", "c"} {
		r.Open(name) // used and dropped at once
	}
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		if cleaned, _ := r.report(); cleaned == 3 {
			break
		}
		runtime.GC() // ask for collections, so the run does not depend on timing
		time.Sleep(10 * time.Millisecond)
	}
	cleaned, open := r.report()
	fmt.Println("handles cleaned up:", cleaned, "of 3")
	fmt.Println("still in the registry:", open)
}
