// How big a filter gets for 100,000 items at different false positive rates,
// and whether asking the library to estimate that rate disturbs a filter you are using.
package main

import (
	"fmt"

	"github.com/bits-and-blooms/bloom/v3"
)

func main() {
	const n = 100_000

	fmt.Printf("for %d items:\n", n)
	fmt.Println("wanted     bits (m)   hashes (k)   bits per item   measured")
	for _, p := range []float64{0.1, 0.01, 0.001, 0.0001} {
		m, k := bloom.EstimateParameters(n, p)
		measured := bloom.EstimateFalsePositiveRate(m, k, n)
		fmt.Printf("%-8v %10d %12d %15.1f   %.4f\n", p, m, k, float64(m)/n, measured)
	}

	f := bloom.NewWithEstimates(1000, 0.01)
	f.AddString("alice")
	f.AddString("bob")
	bloom.EstimateFalsePositiveRate(f.Cap(), f.K(), 1000)
	fmt.Println("\nafter EstimateFalsePositiveRate on a live filter:")
	fmt.Println("  alice:", f.TestString("alice"))
	fmt.Println("  bob:  ", f.TestString("bob"))
}
