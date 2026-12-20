package main

// total adds up the prices.
func total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
