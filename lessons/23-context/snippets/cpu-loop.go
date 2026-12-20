package main

import (
	"context"
	"fmt"
	"time"
)

// countPrimes does pure computation, with no channel to select on, so it asks
// ctx.Err() every so often instead.
func countPrimes(ctx context.Context, limit int) (int, error) {
	count := 0
	for n := 2; n < limit; n++ {
		if n%10_000 == 0 {
			if err := ctx.Err(); err != nil {
				return count, err
			}
		}
		prime := true
		for d := 2; d*d <= n; d++ {
			if n%d == 0 {
				prime = false
				break
			}
		}
		if prime {
			count++
		}
	}
	return count, nil
}

func main() {
	n, err := countPrimes(context.Background(), 100_000)
	fmt.Println("primes below 100,000:", n, "err:", err)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = countPrimes(ctx, 1_000_000_000)
	fmt.Println("below a billion, 20ms deadline: err:", err)
}
