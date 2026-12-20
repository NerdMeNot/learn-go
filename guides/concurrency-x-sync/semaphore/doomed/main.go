// Asking for more than the semaphore's size can never succeed. With a
// context that is never canceled, Acquire waits forever.
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/semaphore"
)

func main() {
	sem := semaphore.NewWeighted(10)
	fmt.Println("acquiring 11 of 10...")
	sem.Acquire(context.Background(), 11)
	fmt.Println("never printed")
}
