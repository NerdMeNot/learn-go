package main

import (
	"fmt"
	"slices"
	"sync"
)

func source(words ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, w := range words {
			out <- w
		}
	}()
	return out
}

// length is one worker: it reads the shared input and has its own output.
func length(in <-chan string) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for w := range in {
			out <- len(w)
		}
	}()
	return out
}

// merge forwards every value of every input to one channel (fan-in), and
// closes it when every input is closed.
func merge[T any](inputs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	in := source("a", "to", "the", "fan", "out", "and", "in", "again")

	// Fan-out: three workers read the same channel; each word goes to one of them.
	workers := []<-chan int{length(in), length(in), length(in)}

	// Fan-in: one channel carries everything the workers send.
	var got []int
	for n := range merge(workers...) {
		got = append(got, n)
	}
	slices.Sort(got) // the arrival order depends on scheduling
	fmt.Println("lengths:", got)
}
