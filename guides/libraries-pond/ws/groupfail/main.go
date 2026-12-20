// A group with one failing task: how long Wait takes, and what happens to the result of
// a task that succeeded.
package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/alitto/pond/v2"
)

func main() {
	pool := pond.NewResultPool[string](3)
	group := pool.NewGroup()

	group.Submit(func() string {
		return "a"
	})
	group.SubmitErr(func() (string, error) {
		time.Sleep(20 * time.Millisecond)
		return "", errors.New("b failed")
	})
	group.Submit(func() string {
		time.Sleep(300 * time.Millisecond)
		fmt.Println("task c finished and returned \"c\"")
		return "c"
	})

	start := time.Now()
	results, err := group.Wait()
	fmt.Printf("Wait returned %q and %v\n", results, err)
	fmt.Println("after at least 250ms:", time.Since(start) >= 250*time.Millisecond)
}
