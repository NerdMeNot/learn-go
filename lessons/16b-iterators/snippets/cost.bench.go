package cost

import "iter"

// The same 1,000 numbers, handed out three ways.
const n = 1000

func Slice() []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

func Seq() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func Chan() <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := range n {
			ch <- i
		}
	}()
	return ch
}

func BufferedChan() <-chan int {
	ch := make(chan int, 100)
	go func() {
		defer close(ch)
		for i := range n {
			ch <- i
		}
	}()
	return ch
}
