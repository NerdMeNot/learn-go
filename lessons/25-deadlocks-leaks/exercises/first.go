package first

// First runs every function in its own goroutine and returns the result of
// whichever finishes first. It must not leak: the goroutines that finish
// later must be able to exit, even though nobody reads their results.
// With no functions, it returns "".
func First(fns ...func() string) string {
	panic("TODO: a channel with room for len(fns) results, one goroutine per fn, return the first receive")
}
