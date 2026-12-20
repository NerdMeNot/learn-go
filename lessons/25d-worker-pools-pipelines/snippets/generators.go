package main

import (
	"fmt"
	"iter"
	"runtime"
	"time"
)

// chanCount is a generator in the goroutine style: a goroutine sends 1..n.
func chanCount(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

// seqCount is the same generator as an iterator: no goroutine, no channel.
func seqCount(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i) {
				return // the loop broke: just stop
			}
		}
	}
}

func main() {
	for v := range chanCount(1_000_000) {
		if v == 3 {
			break // the goroutine is left blocked on its next send
		}
	}
	time.Sleep(10 * time.Millisecond)
	leaked := runtime.NumGoroutine() - 1 // all but main
	fmt.Println("goroutines left behind by the channel generator:", leaked)

	for v := range seqCount(1_000_000) {
		if v == 3 {
			break // the iterator's yield returns false, and it returns
		}
	}
	fmt.Println("goroutines left behind by the iterator:         ", runtime.NumGoroutine()-1-leaked)
}
