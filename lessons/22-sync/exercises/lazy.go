package lazy

import "sync"

// Cached wraps load so that it runs at most once, however many goroutines call
// the returned function at the same time. Every call returns load's value and
// error from that one run.
func Cached(load func() (string, error)) func() (string, error) {
	_ = sync.OnceValues[string, error] // a hint
	panic("TODO: one line with sync.OnceValues")
}
