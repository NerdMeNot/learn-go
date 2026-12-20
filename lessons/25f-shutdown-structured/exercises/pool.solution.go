package pool

import (
	"context"
	"errors"
	"sync"
)

// ErrClosed is what Submit returns once Close has begun.
var ErrClosed = errors.New("pool: closed")

// Pool runs submitted jobs on a fixed number of workers.
type Pool struct {
	mu     sync.RWMutex
	closed bool
	jobs   chan func()
	wg     sync.WaitGroup
}

// New starts n workers (n < 1 counts as 1). Each job is a function to call.
func New(n int) *Pool {
	p := &Pool{jobs: make(chan func(), 16)}
	for range max(n, 1) {
		p.wg.Go(func() {
			for job := range p.jobs {
				job()
			}
		})
	}
	return p
}

// Submit queues a job, or returns ErrClosed if Close has been called. It must
// never panic, even when it races with Close.
func (p *Pool) Submit(job func()) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrClosed
	}
	p.jobs <- job
	return nil
}

// Close stops new jobs, then waits for the queued and running ones to finish.
// If ctx ends first, Close returns ctx.Err() (the workers keep going in the
// background). Calling Close again is allowed.
func (p *Pool) Close(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.jobs)
	}
	p.mu.Unlock()

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
