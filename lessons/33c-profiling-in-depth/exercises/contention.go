package profiling

// EnableContention switches on the block and mutex profiles, recording every event, and
// returns a function that turns both off again (the mutex fraction back to what it was).
func EnableContention() (restore func()) {
	panic("TODO: runtime.SetBlockProfileRate(1); SetMutexProfileFraction(1) returns the old fraction")
}
