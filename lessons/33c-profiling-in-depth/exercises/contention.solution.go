package profiling

import "runtime"

// EnableContention switches on the block and mutex profiles, recording every event, and
// returns a function that turns both off again (the mutex fraction back to what it was).
func EnableContention() (restore func()) {
	runtime.SetBlockProfileRate(1)
	old := runtime.SetMutexProfileFraction(1)
	return func() {
		runtime.SetBlockProfileRate(0)
		runtime.SetMutexProfileFraction(old)
	}
}
