package main

import (
	"fmt"
	"sync"
)

// Pool is a worker pool whose Submit sends straight on the jobs channel.
type Pool struct {
	jobs chan string
	wg   sync.WaitGroup
}

func NewPool() *Pool {
	p := &Pool{jobs: make(chan string, 8)}
	p.wg.Go(func() {
		for j := range p.jobs {
			fmt.Println("worker: did", j)
		}
	})
	return p
}

func (p *Pool) Submit(job string) { p.jobs <- job }

// Close drains the queue and waits for the worker.
func (p *Pool) Close() {
	close(p.jobs)
	p.wg.Wait()
}

func main() {
	p := NewPool()
	p.Submit("email 1")
	p.Close() // shutdown has begun...
	fmt.Println("pool closed")
	p.Submit("email 2") // ...and a request handler that is still running submits one more
}
