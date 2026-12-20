package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"slices"

	"github.com/oklog/ulid/v2"
)

func main() {
	ms := ulid.Now() // every ID below is made "in" this one millisecond

	fmt.Println("ulid.New(ms, rand.Reader):")
	var plain []ulid.ULID
	for range 8 {
		plain = append(plain, ulid.MustNew(ms, rand.Reader))
	}
	for _, id := range plain {
		fmt.Println("  ", id)
	}
	fmt.Println("   in the order they were made?", slices.IsSortedFunc(plain, ulid.ULID.Compare))

	fmt.Println("\nulid.New(ms, ulid.Monotonic(rand.Reader, 0)):")
	entropy := ulid.Monotonic(rand.Reader, 0)
	var counted []ulid.ULID
	for range 8 {
		counted = append(counted, ulid.MustNew(ms, entropy))
	}
	for _, id := range counted {
		fmt.Println("  ", id)
	}
	fmt.Println("   in the order they were made?", slices.IsSortedFunc(counted, ulid.ULID.Compare))

	// How far apart are the random parts of neighbours?
	limit := big.NewInt(1 << 32)
	within := true
	fmt.Print("   gaps between the random parts:")
	for i := 1; i < len(counted); i++ {
		a := new(big.Int).SetBytes(counted[i-1].Entropy())
		b := new(big.Int).SetBytes(counted[i].Entropy())
		gap := b.Sub(b, a)
		fmt.Print(" ", gap)
		if gap.Cmp(limit) > 0 {
			within = false
		}
	}
	fmt.Println()
	fmt.Println("   every gap at most 2^32?", within)
}
