// A task that adds another task to its own pool.
package main

import (
	"fmt"
	"time"

	"github.com/sourcegraph/conc/panics"
	"github.com/sourcegraph/conc/pool"
)

func main() {
	defer func() {
		r := recover()
		fmt.Println("Wait panicked with:", r.(*panics.Recovered).Value)
	}()

	p := pool.New()
	p.Go(func() {
		time.Sleep(50 * time.Millisecond)
		p.Go(func() { fmt.Println("the subtask ran") })
	})
	p.Wait()
	fmt.Println("all done")
}
