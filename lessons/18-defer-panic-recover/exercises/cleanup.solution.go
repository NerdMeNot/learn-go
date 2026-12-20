package cleanup

// Stack collects cleanup functions and runs them later, last added first,
// the way deferred calls run.
type Stack struct {
	fns []func()
}

// Add registers fn to run when Run is called.
func (s *Stack) Add(fn func()) {
	s.fns = append(s.fns, fn)
}

// Run calls every registered function, last added first, then forgets them,
// so a second Run does nothing. A function that panics must not stop the rest:
// Run carries on, and returns how many of them panicked.
func (s *Stack) Run() (panics int) {
	for i := len(s.fns) - 1; i >= 0; i-- {
		if !call(s.fns[i]) {
			panics++
		}
	}
	s.fns = nil
	return panics
}

// call runs fn and reports whether it finished without panicking. The recover
// is in a function deferred by call itself, so it stops fn's panic here.
func call(fn func()) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	fn()
	return true
}
