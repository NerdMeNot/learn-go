package orders

// FirstQuote asks every source for a price and returns the first answer. The
// channel is unbuffered, so every source that answers later waits for ever to send.
func FirstQuote(sources ...func() int) int {
	ch := make(chan int)
	for _, src := range sources {
		go func() { ch <- src() }()
	}
	return <-ch
}

// FirstQuoteFixed has room in the channel for every answer, so no sender waits.
func FirstQuoteFixed(sources ...func() int) int {
	ch := make(chan int, len(sources))
	for _, src := range sources {
		go func() { ch <- src() }()
	}
	return <-ch
}
