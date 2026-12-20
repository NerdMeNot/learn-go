// What a pool does with a panic: Go() makes it vanish, Submit() hands it back as an error.
package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/alitto/pond/v2"
)

func main() {
	pool := pond.NewPool(2)

	pool.Go(func() {
		panic("boom, from a task nobody is waiting for")
	})
	pool.StopAndWait()
	fmt.Println("nothing was printed above this line")
	fmt.Println("failed tasks:", pool.FailedTasks())

	pool = pond.NewPool(2)
	err := pool.Submit(func() {
		panic("boom, from a task somebody is waiting for")
	}).Wait()
	pool.StopAndWait()

	lines := strings.Split(err.Error(), "\n")
	fmt.Println("is ErrPanic:", errors.Is(err, pond.ErrPanic))
	fmt.Println("first line:", lines[0])
	fmt.Println("more than 10 lines:", len(lines) > 10)
	fmt.Println("second line:", lines[1])
}
