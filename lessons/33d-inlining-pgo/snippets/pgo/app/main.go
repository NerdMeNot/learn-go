// Command app counts keys into buckets. Its hot loop calls a Hasher through an interface.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
)

// Hasher turns a key into a number. The program has two; FNV is the one in use.
type Hasher interface{ Sum(key string) uint64 }

type FNV struct{}

func (FNV) Sum(key string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= 1099511628211
	}
	return h
}

// Bytes adds up the bytes: a poor hash, kept for an old test setup.
type Bytes struct{}

func (Bytes) Sum(key string) uint64 {
	var h uint64
	for i := 0; i < len(key); i++ {
		h += uint64(key[i])
	}
	return h
}

// spread mixes the bits of a hash. It costs more than the inlining budget of 80.
func spread(h uint64) uint64 {
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	h ^= h >> 31
	h *= 0xff51afd7ed558ccd
	h ^= h >> 29
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 32
	h ^= h >> 30
	h *= 0xff51afd7ed558ccd
	h ^= h >> 28
	h ^= h >> 31
	h *= 0xff51afd7ed558ccd
	h ^= h >> 29
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 32
	h ^= h >> 27
	h *= 0xc4ceb9fe1a85ec53
	return h
}

// count adds one to the bucket of each key.
func count(h Hasher, keys []string, buckets []int) {
	for _, k := range keys {
		buckets[spread(h.Sum(k))%uint64(len(buckets))]++
	}
}

func main() {
	profile := flag.String("cpuprofile", "", "write a CPU profile to this file")
	rounds := flag.Int("rounds", 12000, "how many times to count the keys")
	hasher := flag.String("hash", "fnv", "fnv or bytes")
	flag.Parse()

	keys := make([]string, 10_000)
	for i := range keys {
		keys[i] = fmt.Sprintf("k%d", i%100)
	}
	h := map[string]Hasher{"fnv": FNV{}, "bytes": Bytes{}}[*hasher]

	if *profile != "" {
		f, err := os.Create(*profile)
		if err != nil {
			panic(err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	buckets := make([]int, 64)
	for range *rounds {
		count(h, keys, buckets)
	}
	fmt.Println("first buckets:", buckets[:3])
}
