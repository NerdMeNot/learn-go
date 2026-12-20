package main

import (
	"fmt"
	"net"
	"runtime/metrics"
	"syscall"
	"time"
)

// threads is the number of OS threads the runtime owns (a metric new in Go 1.26).
func threads() uint64 {
	s := []metrics.Sample{{Name: "/sched/threads/total:threads"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

func main() {
	const n = 100
	fmt.Println("at start:                       threads", threads())

	// 1. A channel receive: the goroutine parks, and its thread runs others.
	block := make(chan struct{})
	for range n {
		go func() { <-block }()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("100 goroutines in <-ch:          threads", threads())

	// 2. A network read: the goroutine parks too; the netpoller wakes it when data comes.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	var keep []net.Conn // the server side of each connection, held open, sending nothing
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			keep = append(keep, c)
		}
	}()
	for range n {
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			panic(err)
		}
		go func() { c.Read(make([]byte, 1)) }()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("100 goroutines in conn.Read:     threads", threads())

	// 3. A blocking system call: the thread goes into the kernel with the goroutine.
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		panic(err)
	}
	for range n {
		go func() { syscall.Read(fds[0], make([]byte, 1)) }()
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Println("100 goroutines in read(2):       threads", threads())
}
