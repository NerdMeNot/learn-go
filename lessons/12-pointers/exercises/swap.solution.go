package swap

// Swap exchanges the ints that a and b point at.
func Swap(a, b *int) {
	*a, *b = *b, *a
}
