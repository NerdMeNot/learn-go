package main

import (
	"fmt"
	"sync"
)

// A broker without a "closed" flag: Close closes the channels, and nothing
// stops a later Publish from sending on them.
type Broker struct {
	mu   sync.Mutex
	subs []chan string
}

func (b *Broker) Subscribe() <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan string, 8)
	b.subs = append(b.subs, ch)
	return ch
}

func (b *Broker) Publish(v string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs {
		ch <- v
	}
}

func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs {
		close(ch)
	}
}

func main() {
	var b Broker
	ch := b.Subscribe()
	b.Publish("one")
	b.Close() // shutting down...
	fmt.Println("got:", <-ch)
	b.Publish("late") // ...while some other goroutine still publishes
}
