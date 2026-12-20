package pool

import (
	"context"
	"errors"
)

// ErrClosed is what Submit returns once Close has begun.
var ErrClosed = errors.New("pool: closed")

// Pool runs submitted jobs on a fixed number of workers.
type Pool struct {
	// TODO: the jobs channel, a WaitGroup for the workers, and a lock with a closed flag
}

// New starts n workers (n < 1 counts as 1). Each job is a function to call.
func New(n int) *Pool {
	panic("TODO: make the jobs channel (a small buffer is fine) and start n workers that range over it")
}

// Submit queues a job, or returns ErrClosed if Close has been called. It must
// never panic, even when it races with Close.
func (p *Pool) Submit(job func()) error {
	panic("TODO: under a read lock, check closed, then send")
}

// Close stops new jobs, then waits for the queued and running ones to finish.
// If ctx ends first, Close returns ctx.Err() (the workers keep going in the
// background). Calling Close again is allowed.
func (p *Pool) Close(ctx context.Context) error {
	panic("TODO: under the write lock, set closed and close the channel once; then wait for the workers in a goroutine and select on that and ctx.Done()")
}
