package osthread

// Thread runs functions one at a time on a single goroutine that is locked to its OS
// thread, for libraries that need every call to come from the same thread.
type Thread struct {
	// TODO: a channel of work for the goroutine, and a way to know it has stopped
}

// New starts the goroutine and locks it to its thread.
func New() *Thread {
	panic("TODO: start a goroutine that calls runtime.LockOSThread, then runs each func it receives")
}

// Do runs f on the thread and returns when f has returned.
func (t *Thread) Do(f func()) {
	panic("TODO: send f to the goroutine, and wait for a signal that it ran")
}

// Close stops the goroutine and waits until it has returned.
func (t *Thread) Close() {
	panic("TODO: close the work channel, then wait for the goroutine to finish")
}
