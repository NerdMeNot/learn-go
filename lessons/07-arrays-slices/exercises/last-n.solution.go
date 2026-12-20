package slicing

// LastN returns the last n elements of s. If s has fewer than n elements, it
// returns all of them; if n is zero or negative, it returns an empty slice.
// It must never panic.
func LastN(s []int, n int) []int {
	n = max(0, min(n, len(s)))
	return s[len(s)-n:]
}
