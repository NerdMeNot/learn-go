package peak

import "sync/atomic"

// Max remembers the largest value observed, from any number of goroutines at once.
// Its zero value is ready to use and has observed nothing: a nil pointer.
type Max struct {
	p atomic.Pointer[int64]
}

// Observe records v. It must never lower the maximum, even when goroutines race.
func (m *Max) Observe(v int64) {
	for {
		old := m.p.Load()
		if old != nil && v <= *old {
			return // something at least as large is already there
		}
		if m.p.CompareAndSwap(old, &v) {
			return
		}
		// another goroutine stored first: look again
	}
}

// Value returns the maximum so far, and false if nothing has been observed.
func (m *Max) Value() (int64, bool) {
	p := m.p.Load() // once: a second Load could see a different pointer
	if p == nil {
		return 0, false
	}
	return *p, true
}
