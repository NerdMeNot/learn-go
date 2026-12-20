package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

type Handle struct {
	name string
	buf  [64]byte
}

// Registry knows every open handle, for a debug page, and counts the ones cleaned up.
type Registry struct {
	mu      sync.Mutex
	open    map[*Handle]string
	cleaned int
}

func (r *Registry) Open(name string) *Handle {
	h := &Handle{name: name}
	r.mu.Lock()
	r.open[h] = name
	r.mu.Unlock()
	runtime.AddCleanup(h, func(r *Registry) { // when h is garbage, count it
		r.mu.Lock()
		r.cleaned++
		r.mu.Unlock()
	}, r)
	return h
}

func (r *Registry) report() (cleaned, open int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cleaned, len(r.open)
}

func main() {
	r := &Registry{open: map[*Handle]string{}}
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
