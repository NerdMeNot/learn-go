package main

import (
	"errors"
	"fmt"
)

// Sharder spreads keys over n shards. NewSharder makes sure n is at least 1.
type Sharder struct {
	n int
}

func NewSharder(n int) (*Sharder, error) {
	if n < 1 {
		return nil, errors.New("sharder: need at least one shard")
	}
	return &Sharder{n: n}, nil
}

func (s *Sharder) Shard(key int) int { return key % s.n }

// Cache holds a Sharder as a field.
type Cache struct {
	sharder Sharder
}

func main() {
	s, _ := NewSharder(4)
	fmt.Println("shard:", s.Shard(10))

	var c Cache // NewSharder never ran for c.sharder
	fmt.Println("shard:", c.sharder.Shard(10))
}
