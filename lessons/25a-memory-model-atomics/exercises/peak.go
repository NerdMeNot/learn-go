package peak

import "sync/atomic"

// Max remembers the largest value observed, from any number of goroutines at once.
// Its zero value is ready to use and has observed nothing: a nil pointer.
type Max struct {
	p atomic.Pointer[int64]
}

// Observe records v. It must never lower the maximum, even when goroutines race.
func (m *Max) Observe(v int64) {
	panic("TODO: a compare-and-swap loop on m.p; nil means nothing observed yet")
}

// Value returns the maximum so far, and false if nothing has been observed.
func (m *Max) Value() (int64, bool) {
	panic("TODO: load m.p once")
}
