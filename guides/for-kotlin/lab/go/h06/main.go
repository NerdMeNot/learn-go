// The Kotlin habit: launch starts children, and the scope waits for them.
package main

import (
	"fmt"
	"time"
)

func main() {
	for i := range 3 {
		go func() {
			time.Sleep(100 * time.Millisecond)
			fmt.Println("worker", i, "done")
		}()
	}
	fmt.Println("started 3 workers")
}
