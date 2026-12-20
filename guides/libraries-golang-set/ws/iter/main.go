// Stop reading from Iter() after the first element, then try to change the set.
package main

import (
	"fmt"
	"time"

	mapset "github.com/deckarep/golang-set/v3"
)

// addWithin reports whether s.Add finishes within a second.
func addWithin(s mapset.Set[int]) string {
	done := make(chan struct{})
	go func() {
		s.Add(99)
		close(done)
	}()
	select {
	case <-done:
		return "Add finished"
	case <-time.After(time.Second):
		return "Add still blocked after 1s"
	}
}

func main() {
	a := mapset.NewSet(1, 2, 3)
	for range a.Iter() {
		break // one is enough
	}
	fmt.Println("Iter(), then break:      ", addWithin(a))

	b := mapset.NewSet(1, 2, 3)
	it := b.Iterator()
	<-it.C
	it.Stop()
	fmt.Println("Iterator(), then Stop(): ", addWithin(b))
}
