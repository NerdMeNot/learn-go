package sizes

var kept []byte

// Fixed makes a slice whose size the compiler knows.
func Fixed() int {
	b := make([]byte, 64)
	return len(b)
}

// Sized makes a slice whose size is known only at run time.
func Sized(n int) int {
	b := make([]byte, n)
	return len(b)
}

// Kept makes a slice and stores it where it outlives the call.
func Kept(n int) {
	kept = make([]byte, n)
}

// Large makes a slice too big for the stack.
func Large() int {
	b := make([]byte, 100_000)
	return len(b)
}
