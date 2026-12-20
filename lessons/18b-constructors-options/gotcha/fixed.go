package main

import (
	"errors"
	"fmt"
)

const defaultShards = 4

// Sharder spreads keys over n shards. Its zero value uses defaultShards.
type Sharder struct {
	n int
}

func NewSharder(n int) (*Sharder, error) {
	if n < 1 {
		return nil, errors.New("sharder: need at least one shard")
	}
	return &Sharder{n: n}, nil
}

func (s *Sharder) Shard(key int) int {
	n := s.n
	if n == 0 { // the zero value: never set up, so use the default
		n = defaultShards
	}
	return key % n
}

// Cache holds a Sharder as a field.
type Cache struct {
	sharder Sharder
}

func main() {
	s, _ := NewSharder(4)
	fmt.Println("shard:", s.Shard(10))

	var c Cache // no constructor ran, and the zero value still works
	fmt.Println("shard:", c.sharder.Shard(10))
}
