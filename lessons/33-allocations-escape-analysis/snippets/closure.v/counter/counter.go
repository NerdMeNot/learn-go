package counter

// Next returns a function that counts its calls.
func Next() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Twice counts with a closure that never leaves the function.
func Twice() int {
	count := 0
	inc := func() { count++ }
	inc()
	inc()
	return count
}
