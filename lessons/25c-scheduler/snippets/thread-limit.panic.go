package main

import (
	"fmt"
	"runtime/debug"
	"syscall"
	"time"
)

func main() {
	debug.SetMaxThreads(50) // the default limit is 10,000 threads
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		panic(err)
	}
	for range 100 { // each blocked read(2) holds a thread
		go func() { syscall.Read(fds[0], make([]byte, 1)) }()
	}
	time.Sleep(time.Second)
	fmt.Println("not reached")
}
