package slicing

// LastN returns the last n elements of s. If s has fewer than n elements, it
// returns all of them; if n is zero or negative, it returns an empty slice.
// It must never panic.
func LastN(s []int, n int) []int {
	panic("TODO: clamp n between 0 and len(s), then return s[len(s)-n:]")
}
