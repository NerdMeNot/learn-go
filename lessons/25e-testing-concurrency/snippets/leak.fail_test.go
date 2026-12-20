package watch

import (
	"testing"
	"testing/synctest"
)

func TestWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		events := make(chan string)
		var got []string
		Watch(events, func(e string) { got = append(got, e) })
		events <- "a"
		events <- "b"
		synctest.Wait() // until the watcher is blocked again, waiting for more
		if len(got) != 2 {
			t.Fatalf("got %v, want 2 events", got)
		}
		// The test forgets to close(events): the watcher waits for ever.
	})
}
