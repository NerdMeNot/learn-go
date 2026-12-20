package merge

// Merge forwards every value from every input channel to one output channel,
// and closes the output once all the inputs are closed and drained. The order
// of values from different inputs does not matter. With no inputs, the output
// is closed straight away.
func Merge(inputs ...<-chan int) <-chan int {
	panic("TODO: one goroutine per input forwards its values; a WaitGroup tells one more goroutine when to close the output")
}
