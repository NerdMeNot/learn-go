package fib

// Fib returns the nth Fibonacci number: Fib(0) is 0, Fib(1) is 1, and each one after
// is the sum of the two before it. Fib(10) is 55.
func Fib(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}
