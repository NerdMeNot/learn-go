package gen

// Generate returns a channel that delivers each word in order and is then
// closed, so that `for w := range Generate(words)` ends. Sending happens in a
// goroutine Generate starts; Generate itself returns at once.
func Generate(words []string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, w := range words {
			out <- w
		}
	}()
	return out
}
