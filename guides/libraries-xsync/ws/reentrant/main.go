// Touching the map from inside Compute, on the key Compute is already holding.
package main

import (
	"fmt"

	"github.com/puzpuzpuz/xsync/v4"
)

func main() {
	m := xsync.NewMap[string, int]()
	m.Store("visits", 1)

	m.Compute("visits", func(old int, _ bool) (int, xsync.ComputeOp) {
		fmt.Println("inside Compute, about to store")
		m.Store("visits", old+1)
		return old + 1, xsync.UpdateOp
	})
	fmt.Println("done")
}
