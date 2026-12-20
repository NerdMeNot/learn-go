package osthread

import "runtime"

// Thread runs functions one at a time on a single goroutine that is locked to its OS
// thread, for libraries that need every call to come from the same thread.
type Thread struct {
	work    chan func()
	stopped chan struct{}
}

// New starts the goroutine and locks it to its thread.
func New() *Thread {
	t := &Thread{work: make(chan func()), stopped: make(chan struct{})}
	go func() {
		// No UnlockOSThread: when this goroutine returns, the runtime ends the thread,
		// along with any per-thread state the functions left behind.
		runtime.LockOSThread()
		defer close(t.stopped)
		for f := range t.work {
			f()
		}
	}()
	return t
}

// Do runs f on the thread and returns when f has returned.
func (t *Thread) Do(f func()) {
	done := make(chan struct{})
	t.work <- func() {
		defer close(done)
		f()
	}
	<-done
}

// Close stops the goroutine and waits until it has returned.
func (t *Thread) Close() {
	close(t.work)
	<-t.stopped
}
