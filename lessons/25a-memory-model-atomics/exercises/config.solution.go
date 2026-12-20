package config

import "sync/atomic"

// Config is read by many goroutines and never changed once published.
type Config struct {
	Version int
	Name    string
}

// Holder publishes the current Config. Readers call Load; writers call Update.
type Holder struct {
	p atomic.Pointer[Config]
}

func NewHolder(c Config) *Holder {
	h := &Holder{}
	h.p.Store(&c)
	return h
}

// Load returns the current Config. The caller must not change it.
func (h *Holder) Load() *Config { return h.p.Load() }

// Update replaces the Config with change(a copy of the current one). Updates from
// many goroutines at once must all take effect, and a Config that was already
// published must never change.
func (h *Holder) Update(change func(Config) Config) {
	for {
		old := h.p.Load()
		next := change(*old) // a copy: the published Config is never touched
		if h.p.CompareAndSwap(old, &next) {
			return
		}
		// another Update published first: apply change to its result instead
	}
}
