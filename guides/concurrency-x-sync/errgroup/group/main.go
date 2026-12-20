// A zero errgroup.Group: Go starts each function, Wait returns the first
// error. Without WithContext nothing is canceled: every fetch runs to the end.
package main

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

var finished atomic.Int32

func fetch(name string) (string, error) {
	defer finished.Add(1)
	if name == "b" {
		return "", errors.New("b: 503 Service Unavailable")
	}
	time.Sleep(50 * time.Millisecond)
	return "page " + name, nil
}

func main() {
	names := []string{"a", "b", "c", "d"}
	pages := make([]string, len(names))

	var g errgroup.Group
	for i, name := range names {
		g.Go(func() error {
			page, err := fetch(name)
			if err != nil {
				return err
			}
			pages[i] = page
			return nil
		})
	}
	err := g.Wait()

	fmt.Println("Wait returned:", err)
	fmt.Println("fetches that ran to the end:", finished.Load())
	fmt.Printf("pages: %q\n", pages)
}
