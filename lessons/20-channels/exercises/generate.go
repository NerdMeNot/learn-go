package gen

// Generate returns a channel that delivers each word in order and is then
// closed, so that `for w := range Generate(words)` ends. Sending happens in a
// goroutine Generate starts; Generate itself returns at once.
func Generate(words []string) <-chan string {
	panic("TODO: make a channel, start a goroutine that sends every word and then closes it, return the channel")
}
