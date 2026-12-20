package cleanup

// Stack collects cleanup functions and runs them later, last added first,
// the way deferred calls run.
type Stack struct {
	fns []func()
}

// Add registers fn to run when Run is called.
func (s *Stack) Add(fn func()) {
	panic("TODO: append fn")
}

// Run calls every registered function, last added first, then forgets them,
// so a second Run does nothing. A function that panics must not stop the rest:
// Run carries on, and returns how many of them panicked.
func (s *Stack) Run() (panics int) {
	panic("TODO: loop from the end; call each fn through a helper that defers a recover")
}
