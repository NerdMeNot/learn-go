package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// Order is one row of the data every version of the program works on.
type Order struct {
	ID      int
	Country string
	Cents   int
	Paid    bool
}

// orders is the same twelve orders in every program, so only the pipeline code differs.
var orders = []Order{
	{1, "DE", 4_200, true}, {2, "FR", 12_950, true}, {3, "DE", 990, false},
	{4, "IN", 31_000, true}, {5, "FR", 2_500, true}, {6, "US", 8_800, false},
	{7, "IN", 1_250, true}, {8, "US", 19_900, true}, {9, "DE", 15_000, true},
	{10, "FR", 700, true}, {11, "US", 5_400, true}, {12, "IN", 9_900, false},
}

// countryTotal is one row of the revenue report.
type countryTotal struct {
	Country string
	Cents   int
}

// Customer is what the slow lookup returns.
type Customer struct {
	ID   int
	Name string
}

// service stands in for a remote call: each lookup takes a few milliseconds (a
// different time per id, so calls finish out of order), honours its context, and
// counts how many calls are in flight at once.
type service struct {
	failID      int // the id whose lookup fails; 0 for none
	calls       atomic.Int64
	inFlight    atomic.Int64
	maxInFlight atomic.Int64
}

func (s *service) lookup(ctx context.Context, id int) (Customer, error) {
	s.calls.Add(1)
	n := s.inFlight.Add(1)
	defer s.inFlight.Add(-1)
	for {
		m := s.maxInFlight.Load()
		if n <= m || s.maxInFlight.CompareAndSwap(m, n) {
			break
		}
	}
	if id == s.failID {
		return Customer{}, fmt.Errorf("lookup %d: service unavailable", id)
	}
	select {
	case <-time.After(time.Duration(5+(id*7)%11) * time.Millisecond):
		return Customer{id, fmt.Sprintf("customer-%d", id)}, nil
	case <-ctx.Done():
		return Customer{}, ctx.Err()
	}
}

// euros formats cents for printing.
func euros(c int) string { return fmt.Sprintf("%d.%02d", c/100, c%100) }
