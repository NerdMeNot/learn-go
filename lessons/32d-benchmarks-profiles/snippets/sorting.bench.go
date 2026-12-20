package sorting

import "math/rand/v2"

// Shuffled returns n numbers in a random order.
func Shuffled(n int) []int {
	r := rand.New(rand.NewPCG(1, 2))
	return r.Perm(n)
}
