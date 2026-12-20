package main

import (
	"fmt"
	"iter"
	"runtime"
	"slices"
)

func firstNoStop(xs []int) int {
	next, _ := iter.Pull(slices.Values(xs))
	v, _ := next()
	return v // stop is never called
}

func firstWithStop(xs []int) int {
	next, stop := iter.Pull(slices.Values(xs))
	defer stop()
	v, _ := next()
	return v
}

func main() {
	xs := []int{1, 2, 3}
	fmt.Println("goroutines at start:", runtime.NumGoroutine())

	for range 1000 {
		firstWithStop(xs)
	}
	fmt.Println("after 1000 calls with stop:   ", runtime.NumGoroutine())

	for range 1000 {
		firstNoStop(xs)
	}
	runtime.GC()
	fmt.Println("after 1000 calls without stop:", runtime.NumGoroutine())
}
