package main

import "fmt"

func main() {
	prices := []int{10, 20, 30}
	for i := range prices {
		prices[i] = prices[i] * 2
	}
	fmt.Println(prices)
}
