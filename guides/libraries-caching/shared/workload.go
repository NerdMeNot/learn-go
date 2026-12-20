package main

import "math/rand/v2"

// zipfKeys returns n requests for keys 0..universe-1, Zipf-distributed: a few keys are asked
// for very often and most rarely, as with users, products or pages. The seed is fixed, so
// every cache on the page is given the same sequence.
func zipfKeys(n int, universe uint64) []uint64 {
	r := rand.New(rand.NewPCG(1, 2))
	z := rand.NewZipf(r, 1.07, 1, universe-1)
	keys := make([]uint64, n)
	for i := range keys {
		keys[i] = z.Uint64()
	}
	return keys
}
