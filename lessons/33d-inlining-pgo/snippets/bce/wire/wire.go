package wire

// Uint32 reads four bytes, lowest first: four bounds checks.
func Uint32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

// Uint32Hint checks once, up front. After it, b[0] to b[3] are known to be in range.
func Uint32Hint(b []byte) uint32 {
	_ = b[3] // bounds check hint to the compiler
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

// Sum ranges over the slice: i is always in range, so there is nothing to check.
func Sum(xs []int) int {
	total := 0
	for i := range xs {
		total += xs[i]
	}
	return total
}

// SumFirst counts to n, which may be past the end: each xs[i] is checked.
func SumFirst(xs []int, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += xs[i]
	}
	return total
}

// SumFirstHint reslices first: one check of n, none in the loop.
func SumFirstHint(xs []int, n int) int {
	xs = xs[:n]
	total := 0
	for i := 0; i < n; i++ {
		total += xs[i]
	}
	return total
}
