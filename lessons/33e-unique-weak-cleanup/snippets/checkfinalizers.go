package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Handle struct {
	name string
	buf  [64]byte
}

type BigHandle struct {
	name string
	buf  [4096]byte
}

// Registry is the gotcha's registry, for either kind of handle.
type Registry[H any] struct {
	mu      sync.Mutex
	open    map[*H]bool
	cleaned int
}

func (r *Registry[H]) Open() *H {
	h := new(H)
	r.mu.Lock()
	r.open[h] = true
	r.mu.Unlock()
	runtime.AddCleanup(h, func(r *Registry[H]) { r.mu.Lock(); r.cleaned++; r.mu.Unlock() }, r)
	return h
}

func child() {
	if os.Getenv("CHILD") == "big" {
		(&Registry[BigHandle]{open: map[*BigHandle]bool{}}).Open()
	} else {
		(&Registry[Handle]{open: map[*Handle]bool{}}).Open()
	}
	for range 5 {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
}

func main() {
	if os.Getenv("CHILD") != "" {
		child()
		return
	}
	// The same as running `GODEBUG=checkfinalizers=1 ./program` in a shell, twice.
	for _, kind := range []string{"small", "big"} {
		fmt.Println("== a registry of", kind, "handles")
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "CHILD="+kind, "GODEBUG=checkfinalizers=1")
		out, err := cmd.CombinedOutput()
		for line := range strings.Lines(string(out)) {
			if strings.HasPrefix(line, "runtime stack:") {
				break // the rest is the runtime's own stack
			}
			if !strings.HasPrefix(line, "checkfinalizers:") { // per-GC queue lengths
				fmt.Print(line)
			}
		}
		fmt.Println("exit error:", err)
	}
}
