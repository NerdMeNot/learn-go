package main

import (
	"fmt"
	"os"
	"sync"
)

var price = sync.OnceValue(func() int {
	fmt.Println("(looking up the ticket price)")
	return 12
})

var hours = sync.OnceValues(func() (string, error) {
	fmt.Println("(reading hours.txt)")
	b, err := os.ReadFile("hours.txt") // there is no such file
	return string(b), err
})

func main() {
	fmt.Println("price:", price())
	fmt.Println("price:", price())

	for range 2 {
		_, err := hours()
		fmt.Println("error:", err)
	}
}
