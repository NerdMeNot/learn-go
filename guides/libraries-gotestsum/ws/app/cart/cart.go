// Package cart adds up what a customer is buying.
package cart

// Total adds up prices in cents.
func Total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}

// PercentOff takes a percentage off a price in cents.
func PercentOff(cents, percent int) int {
	return cents - percent/100*cents
}
