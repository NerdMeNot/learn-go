package slicing

// RemoveAt returns a new slice with the element at index i left out. It must
// not change s: the caller may still be using it. An i outside s returns a
// copy of s unchanged.
func RemoveAt(s []string, i int) []string {
	panic("TODO: build a new slice (make one, or start from nil) instead of append(s[:i], s[i+1:]...)")
}
