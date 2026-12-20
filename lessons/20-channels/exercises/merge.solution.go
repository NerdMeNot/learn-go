package merge

import "sync"

// Merge forwards every value from every input channel to one output channel,
// and closes the output once all the inputs are closed and drained. The order
// of values from different inputs does not matter. With no inputs, the output
// is closed straight away.
func Merge(inputs ...<-chan int) <-chan int {
	out := make(chan int)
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
		close(out) // the only close, after every sender is done
	}()
	return out
}
