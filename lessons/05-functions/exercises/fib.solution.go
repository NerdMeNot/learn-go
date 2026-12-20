package funcs

// Fib returns a function that gives the Fibonacci numbers one call at a
// time: 0, 1, 1, 2, 3, 5, 8, ... Each function returned by Fib keeps its own
// place in the sequence.
func Fib() func() int {
	a, b := 0, 1
	return func() int {
		n := a
		a, b = b, a+b
		return n
	}
}
