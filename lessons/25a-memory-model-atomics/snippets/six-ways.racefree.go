package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Each function writes msg in one goroutine and reads it in another. What makes the
// read safe is a different "synchronized before" rule each time.

func goStatement() string {
	msg := "set before go"
	result := make(chan string)
	go func() { result <- msg }() // the go statement comes before the goroutine starts
	return <-result
}

func send() string {
	var msg string
	ch := make(chan int, 1)
	go func() {
		msg = "set before a send"
		ch <- 1 // a send comes before the receive that gets it completes
	}()
	<-ch
	return msg
}

func closing() string {
	var msg string
	done := make(chan struct{})
	go func() {
		msg = "set before close"
		close(done) // a close comes before a receive that sees the channel closed
	}()
	<-done
	return msg
}

func mutex() string {
	var mu sync.Mutex
	var msg string
	mu.Lock()
	go func() {
		msg = "set before Unlock"
		mu.Unlock() // an Unlock comes before the next Lock returns
	}()
	mu.Lock()
	defer mu.Unlock()
	return msg
}

func waitGroup() string {
	var wg sync.WaitGroup
	var msg string
	wg.Go(func() { msg = "set before the goroutine returns" }) // Done comes before Wait returns
	wg.Wait()
	return msg
}

func once() string {
	var o sync.Once
	var msg string
	var wg sync.WaitGroup
	for range 3 { // whichever goroutine runs f, every Do returns after it has finished
		wg.Go(func() { o.Do(func() { msg = "set inside once.Do" }) })
	}
	wg.Wait()
	o.Do(func() {})
	return msg
}

func atomicFlag() string {
	var msg string
	var ready atomic.Bool
	go func() {
		msg = "set before an atomic Store"
		ready.Store(true) // a Store comes before the Load that sees it
	}()
	for !ready.Load() {
	}
	return msg
}

func main() {
	for _, f := range []func() string{goStatement, send, closing, mutex, waitGroup, once, atomicFlag} {
		fmt.Println(f())
	}
}
