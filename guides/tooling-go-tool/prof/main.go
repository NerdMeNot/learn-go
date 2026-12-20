package main

import (
	"fmt"

	"example.com/prof/stats"
)

func main() {
	xs := []float64{3, 1, 4, 1, 5, 9, 2, 6}
	fmt.Println("sum", stats.Sum(xs), "mean", stats.Mean(xs), "primes below 50:", stats.CountPrimes(50))
}
