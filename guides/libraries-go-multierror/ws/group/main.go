package main

import (
	"fmt"
	"sort"

	"github.com/hashicorp/go-multierror"
)

func main() {
	var g multierror.Group
	for _, host := range []string{"alpha", "bravo", "charlie", "delta"} {
		g.Go(func() error {
			if host == "bravo" || host == "delta" {
				return fmt.Errorf("%s: connection refused", host)
			}
			return nil
		})
	}

	merr := g.Wait()
	// The goroutines finish in any order, so sort the errors by message.
	sort.Sort(merr)
	fmt.Print(merr)
	fmt.Println(len(merr.Errors), "of 4 failed")
}
