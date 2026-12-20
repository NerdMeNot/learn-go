// Package stats has a few small functions to measure, profile and disassemble.
package stats

// Sum adds up xs.
func Sum(xs []float64) float64 {
	var total float64
	for _, x := range xs {
		total += x
	}
	return total
}

// Mean is the average of xs, and 0 for an empty slice.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	return Sum(xs) / float64(len(xs))
}

// Point is a pair of coordinates.
type Point struct{ X, Y int }

// NewPoint returns a pointer, so the Point has to outlive the call: it escapes to the heap.
func NewPoint(x, y int) *Point {
	return &Point{x, y}
}

// CountPrimes counts the primes below n the slow way, to give a profile something to find.
func CountPrimes(n int) int {
	count := 0
	for i := 2; i < n; i++ {
		if isPrime(i) {
			count++
		}
	}
	return count
}

func isPrime(n int) bool {
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}
