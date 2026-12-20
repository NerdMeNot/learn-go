package main

import (
	"fmt"
	"runtime"
)

// down recurses depth times; each call's frame holds a 100-byte array.
func down(depth int) byte {
	var frame [100]byte
	if depth == 0 {
		return frame[0]
	}
	return down(depth-1) + frame[depth%100]
}

func stackInUse() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.StackInuse
}

func main() {
	const g = 100 // goroutines per measurement, to average out the noise
	for _, depth := range []int{0, 10, 100, 1_000, 10_000} {
		before := stackInUse()
		reached, release := make(chan struct{}), make(chan struct{})
		for range g {
			go func() {
				down(depth)
				reached <- struct{}{}
				<-release // stay alive, stack and all, until measured
			}()
		}
		for range g {
			<-reached
		}
		perGoroutine := (stackInUse() - before) / g
		fmt.Printf("calls %6d deep: about %5d KiB of stack per goroutine\n", depth, (perGoroutine+512)/1024)
		close(release)
	}
}
