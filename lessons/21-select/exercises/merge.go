package merge

// Merge returns a channel that carries every value from a and from b, in the
// order they arrive, and is closed once both a and b are closed.
func Merge(a, b <-chan int) <-chan int {
	panic("TODO: start a goroutine with a for-select over a and b; set a channel to nil once it is closed, and close out when both are nil")
}
