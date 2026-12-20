package runall

// RunAll runs every task in its own goroutine and waits for all of them.
// A task that panics must not crash the program: its panic becomes an error,
// errs[i], that mentions the panic's value. A task that returns normally gets
// a nil error. errs has one entry per task, in the order of tasks.
func RunAll(tasks []func()) (errs []error) {
	panic("TODO: recover inside each goroutine (a recover in RunAll's own goroutine cannot see their panics)")
}
