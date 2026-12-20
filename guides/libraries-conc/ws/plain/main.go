// A panic in a plain goroutine: the recover in main never sees it.
package main

import (
	"fmt"
	"time"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered in main:", r)
		}
	}()

	go func() {
		panic("corrupt jpeg header")
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Println("all done")
}
