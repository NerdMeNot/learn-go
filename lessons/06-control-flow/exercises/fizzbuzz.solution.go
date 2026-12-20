package flow

import "strconv"

// FizzBuzz returns "Fizz" if n is a multiple of 3, "Buzz" if it is a multiple
// of 5, "FizzBuzz" if it is both, and otherwise n itself as text.
func FizzBuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(n)
	}
}
