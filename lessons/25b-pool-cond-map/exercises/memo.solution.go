package memo

import "sync"

// Memo computes a value per key at most once, however many goroutines ask for it.
type Memo struct {
	compute func(key string) (int, error)
	calls   sync.Map // key -> func() (int, error), made with sync.OnceValues
}

func New(compute func(key string) (int, error)) *Memo {
	return &Memo{compute: compute}
}

// Get returns compute(key), computing it on the first call for that key only.
// An error is remembered like a value.
func (m *Memo) Get(key string) (int, error) {
	f, ok := m.calls.Load(key)
	if !ok {
		// Several goroutines may get here at once; LoadOrStore keeps one function,
		// and OnceValues makes every caller of it wait for the same single compute.
		f, _ = m.calls.LoadOrStore(key, sync.OnceValues(func() (int, error) { return m.compute(key) }))
	}
	return f.(func() (int, error))()
}
