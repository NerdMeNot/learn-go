package main

import (
	"errors"
	"fmt"
)

// A named result is a variable; a deferred function can change it after return.
func answer() (n int) {
	defer func() { n *= 2 }()
	return 21
}

// An unnamed result is copied out at return; changing a local afterwards does nothing.
func unnamed() int {
	n := 21
	defer func() { n *= 2 }()
	return n
}

// writer stands in for a file whose Close can fail (a full disk, a lost connection).
type writer struct{}

func (writer) Write(s string) error { return nil }
func (writer) Close() error         { return errors.New("close: disk full") }

// save reports a failed Close through its named result, if nothing failed before it.
func save(w writer) (err error) {
	defer func() {
		if cerr := w.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return w.Write("data")
}

func main() {
	fmt.Println("answer:", answer())
	fmt.Println("unnamed:", unnamed())
	fmt.Println("save:", save(writer{}))
}
