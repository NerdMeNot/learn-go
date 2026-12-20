package counter

// Counter counts events by name. Many goroutines call Inc at the same time,
// so every access to the map must hold the mutex. Its zero value is ready
// to use: the map is made on the first Inc.
type Counter struct {
	// TODO: a sync.Mutex and a map[string]int
}

// Inc adds one to name's count.
func (c *Counter) Inc(name string) {
	panic("TODO: lock, make the map if it is nil, add one, unlock (defer the Unlock)")
}

// Get returns name's count, 0 if it was never counted.
func (c *Counter) Get(name string) int {
	panic("TODO: lock, read, unlock: reads need the lock too")
}
