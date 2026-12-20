package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
)

type File struct {
	fd   int
	name [64]byte
}

var closed atomic.Bool

func Open() *File {
	f := &File{fd: 3}
	runtime.AddCleanup(f, func(int) { closed.Store(true) }, f.fd) // "close the fd"
	return f
}

// use stands for a long system call on the raw descriptor.
func use(fd int) bool {
	for range 5 {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	return !closed.Load()
}

func main() {
	f := Open()
	fmt.Println("without KeepAlive, fd still open during use:", use(f.fd)) // f's last use is f.fd

	closed.Store(false)
	g := Open()
	ok := use(g.fd)
	runtime.KeepAlive(g) // g counts as used until here
	fmt.Println("with KeepAlive, fd still open during use:   ", ok)
}
