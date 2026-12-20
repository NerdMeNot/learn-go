package main

import (
	"fmt"
	"sync"
)

// Broker sends each published value to every subscriber. A subscriber whose
// buffer is full misses the value: one slow reader never holds up the rest.
type Broker[T any] struct {
	mu      sync.Mutex
	subs    map[chan T]int // subscriber -> values it missed
	closed  bool
	dropped int
}

func NewBroker[T any]() *Broker[T] {
	return &Broker[T]{subs: map[chan T]int{}}
}

// Subscribe returns a channel with room for buf values, and a function to leave.
func (b *Broker[T]) Subscribe(buf int) (<-chan T, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan T, buf)
	if b.closed {
		close(ch)
		return ch, func() {}
	}
	b.subs[ch] = 0
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
	}
}

// Publish never blocks: a full subscriber misses this value.
func (b *Broker[T]) Publish(v T) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return // publishing after Close is a no-op, not a send on a closed channel
	}
	for ch := range b.subs {
		select {
		case ch <- v:
		default:
			b.subs[ch]++
			b.dropped++
		}
	}
}

// Close ends every subscriber's range loop.
func (b *Broker[T]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for ch := range b.subs {
		close(ch)
	}
	clear(b.subs)
}

func main() {
	b := NewBroker[string]()
	fast, _ := b.Subscribe(8)
	slow, _ := b.Subscribe(2) // never read until the end
	gone, leave := b.Subscribe(8)

	b.Publish("one")
	leave() // this subscriber leaves after the first value
	for _, v := range []string{"two", "three", "four", "five"} {
		b.Publish(v)
	}
	fmt.Println("values dropped:", b.dropped)
	b.Close()
	b.Publish("six") // after Close: ignored

	for _, s := range []struct {
		name string
		ch   <-chan string
	}{{"fast", fast}, {"slow", slow}, {"gone", gone}} {
		var got []string
		for v := range s.ch { // ends because Close (or leave) closed the channel
			got = append(got, v)
		}
		fmt.Println(s.name, "got:", got)
	}
}
