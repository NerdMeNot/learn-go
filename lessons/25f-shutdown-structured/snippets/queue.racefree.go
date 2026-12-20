package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

var ErrClosed = errors.New("pool: closed")

// Pool's Submit and Close share a lock, so a Submit either gets its job in
// before Close, or is told the pool is closed. It never sends on a closed channel.
type Pool struct {
	mu     sync.RWMutex
	closed bool
	jobs   chan string
	wg     sync.WaitGroup
	done   atomic.Int32
}

func NewPool(workers int) *Pool {
	p := &Pool{jobs: make(chan string, 8)}
	for range workers {
		p.wg.Go(func() {
			for range p.jobs {
				p.done.Add(1)
			}
		})
	}
	return p
}

func (p *Pool) Submit(job string) error {
	p.mu.RLock() // many Submits at once; Close waits for them
	defer p.mu.RUnlock()
	if p.closed {
		return ErrClosed
	}
	p.jobs <- job
	return nil
}

func (p *Pool) Close() {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.jobs) // every Submit that got in has finished its send
	}
	p.mu.Unlock()
	p.wg.Wait() // the workers drain what was queued
}

func main() {
	p := NewPool(3)
	var accepted, refused atomic.Int32
	var wg sync.WaitGroup
	for i := range 200 { // 200 submitters racing with Close
		wg.Go(func() {
			if err := p.Submit(fmt.Sprint("job ", i)); errors.Is(err, ErrClosed) {
				refused.Add(1)
			} else {
				accepted.Add(1)
			}
		})
		if i == 100 {
			go p.Close()
		}
	}
	wg.Wait()
	p.Close() // safe to call twice; returns once the workers have drained
	fmt.Println("accepted + refused:", accepted.Load()+refused.Load())
	fmt.Println("every accepted job was done:", p.done.Load() == accepted.Load())
}
