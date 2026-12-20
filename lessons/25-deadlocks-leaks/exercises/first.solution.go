package first

// First runs every function in its own goroutine and returns the result of
// whichever finishes first. It must not leak: the goroutines that finish
// later must be able to exit, even though nobody reads their results.
// With no functions, it returns "".
func First(fns ...func() string) string {
	if len(fns) == 0 {
		return ""
	}
	ch := make(chan string, len(fns))
	for _, f := range fns {
		go func() { ch <- f() }()
	}
	return <-ch
}
