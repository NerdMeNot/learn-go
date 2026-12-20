package main

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
)

// Result is a value or the error that stopped it: one item's outcome.
type Result[T any] struct {
	Val T
	Err error
}

// Try runs f and packs its two results into one.
func Try[T any](f func() (T, error)) Result[T] {
	v, err := f()
	return Result[T]{v, err}
}

// parseAll parses every string in its own goroutine. A failure is a result,
// not a reason to stop the others.
func parseAll(inputs []string) []Result[int] {
	out := make([]Result[int], len(inputs))
	var wg sync.WaitGroup
	for i, s := range inputs {
		wg.Go(func() {
			out[i] = Try(func() (int, error) { return strconv.Atoi(s) })
		})
	}
	wg.Wait()
	return out
}

func main() {
	results := parseAll([]string{"12", "x7", "30", "", "4"})

	sum, failed := 0, []error{}
	for i, r := range results {
		if r.Err != nil {
			failed = append(failed, fmt.Errorf("item %d: %w", i, r.Err))
			continue
		}
		sum += r.Val
	}
	fmt.Println("sum of the good ones:", sum)
	fmt.Println(errors.Join(failed...)) // the caller decides: report all, stop at first, ignore
	fmt.Println("is a syntax error:", errors.Is(failed[0], strconv.ErrSyntax))
}
