package main

import (
	"context"
	"fmt"
	"runtime"

	"github.com/NerdMeNot/catena"
	"github.com/NerdMeNot/catena/parallel"
)

func main() {
	ctx := context.Background()
	ids := catena.FromSlice(orders).Filter(paid).Map(func(o Order) int { return o.ID })

	// Building the pipeline calls nothing; each terminal runs it again.
	s := &service{}
	lookups := ids.Then(parallel.Map(ctx, 4, s.lookup))
	fmt.Println("calls after building:", s.calls.Load())
	n, err := lookups.Count()
	fmt.Println("calls after Count:", s.calls.Load(), "customers:", n, err)
	cs, err := lookups.Collect()
	fmt.Println("calls after Collect:", s.calls.Load(), "customers:", len(cs), err)

	// Cancelling the caller's context ends the stage with ctx.Err().
	s = &service{}
	cctx, cancel := context.WithCancel(ctx)
	stopAt5 := func(ctx context.Context, id int) (Customer, error) {
		if id == 5 {
			cancel()
		}
		return s.lookup(ctx, id)
	}
	cs, err = ids.Then(parallel.Map(cctx, 4, stopAt5)).Collect()
	fmt.Printf("cancelled: fewer than 9 customers: %v, error: %v\n", len(cs) < 9, err)
	fmt.Println("goroutines still running:", runtime.NumGoroutine())
}
