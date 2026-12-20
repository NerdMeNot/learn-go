package watch

// Watch sends each event to handle, in a goroutine of its own.
func Watch(events <-chan string, handle func(string)) {
	go func() {
		for e := range events { // ends only when events is closed
			handle(e)
		}
	}()
}
