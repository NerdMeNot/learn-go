// Package shop prices a basket.
package shop

// Total adds up prices, in cents, and applies a discount code.
func Total(prices []int, code string) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum - sum*discount(code)/100
}

// discount is the percentage a code takes off. Unexported: not part of the API.
func discount(code string) int {
	switch code {
	case "TEN":
		return 10
	case "HALF":
		return 50
	}
	return 0
}
