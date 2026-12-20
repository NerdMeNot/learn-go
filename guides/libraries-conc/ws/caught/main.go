// The same panic in a conc.WaitGroup: it comes back out of Wait, in main.
package main

import (
	"fmt"
	"strings"

	"github.com/sourcegraph/conc"
	"github.com/sourcegraph/conc/panics"
)

func resize(name string) {
	if name == "corrupt.jpg" {
		panic("corrupt jpeg header")
	}
}

func main() {
	defer func() {
		r := recover()
		fmt.Println("recovered in main:", r != nil)
		rec, ok := r.(*panics.Recovered)
		if !ok {
			return
		}
		fmt.Printf("type: %T\n", r)
		fmt.Println("value:", rec.Value)
		fmt.Println("stack mentions resize:", strings.Contains(string(rec.Stack), "main.resize"))
	}()

	var wg conc.WaitGroup
	for _, name := range []string{"a.jpg", "corrupt.jpg", "c.jpg"} {
		wg.Go(func() { resize(name) })
	}
	wg.Wait()
	fmt.Println("all done")
}
