package pool

import "context"

// Workers starts n workers (n < 1 counts as 1) that read jobs, call f on each,
// and send the result on the channel Workers returns. That channel is closed
// once every worker has returned: when jobs is closed and drained, or when
// ctx is done (then the workers stop without finishing the remaining jobs).
// No worker may be left blocked, even when nobody reads the results.
func Workers(ctx context.Context, n int, jobs <-chan int, f func(int) int) <-chan int {
	panic("TODO: n goroutines with wg.Go, each selecting on its receive and its send against ctx.Done(), and one goroutine that closes the output after wg.Wait()")
}
