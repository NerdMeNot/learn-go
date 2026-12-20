package first

// Check runs every check in its own goroutine and returns the first error any
// of them reports (any one, if several fail), or nil if none fails. Check may
// return as soon as it has an error, but it must not leave goroutines blocked
// forever: every goroutine it starts must be able to finish.
func Check(checks []func() error) error {
	panic("TODO: give the results channel room for every result, so no sender waits for a receiver that has returned")
}
