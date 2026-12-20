package slicing

// RemoveAt returns a new slice with the element at index i left out. It must
// not change s: the caller may still be using it. An i outside s returns a
// copy of s unchanged.
func RemoveAt(s []string, i int) []string {
	out := make([]string, 0, len(s))
	for j, v := range s {
		if j != i {
			out = append(out, v)
		}
	}
	return out
}
