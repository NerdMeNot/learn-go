package first

// Check runs every check in its own goroutine and returns the first error any
// of them reports (any one, if several fail), or nil if none fails. Check may
// return as soon as it has an error, but it must not leave goroutines blocked
// forever: every goroutine it starts must be able to finish.
func Check(checks []func() error) error {
	errs := make(chan error, len(checks)) // room for every result: no send ever waits
	for _, check := range checks {
		go func() { errs <- check() }()
	}
	for range checks {
		if err := <-errs; err != nil {
			return err
		}
	}
	return nil
}
