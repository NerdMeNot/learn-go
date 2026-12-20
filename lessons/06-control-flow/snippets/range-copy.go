package main

import "fmt"

func main() {
	prices := []int{10, 20, 30}
	for _, price := range prices {
		price = price * 2
	}
	fmt.Println(prices)
}
