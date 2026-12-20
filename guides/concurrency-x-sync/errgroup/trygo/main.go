// TryGo starts a function only if the limit has room, and says whether it did.
package main

import (
	"fmt"

	"golang.org/x/sync/errgroup"
)

func main() {
	var g errgroup.Group
	g.SetLimit(2)

	release := make(chan struct{})
	work := func() error { <-release; return nil }

	for i := 1; i <= 3; i++ {
		fmt.Printf("TryGo #%d started: %v\n", i, g.TryGo(work))
	}

	close(release) // let the two running functions finish
	g.Wait()
	fmt.Println("after Wait, TryGo started:", g.TryGo(work))
	g.Wait()
}
