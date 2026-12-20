package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

// Linux keeps a name for each thread in /proc/thread-self/comm: per-thread state,
// like a C library's thread-local variables or a thread's network namespace.
func threadName() string {
	b, _ := os.ReadFile("/proc/thread-self/comm")
	return strings.TrimSpace(string(b))
}

// work names the thread it is on, then checks 20 times whether it is still there.
func work(lock bool) int {
	if lock {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
	}
	os.WriteFile("/proc/thread-self/comm", []byte("worker"), 0)
	stayed := 0
	for range 20 {
		time.Sleep(time.Millisecond) // the goroutine parks; it may wake on another thread
		if threadName() == "worker" {
			stayed++
		}
	}
	return stayed
}

func main() {
	for range 3 { // other goroutines, to keep the threads busy
		go func() {
			for {
				time.Sleep(100 * time.Microsecond)
			}
		}()
	}
	result := make(chan int)
	go func() { result <- work(false) }()
	fmt.Println("not locked: on the named thread", <-result, "of 20 times")
	go func() { result <- work(true) }()
	fmt.Println("locked:     on the named thread", <-result, "of 20 times")
}
