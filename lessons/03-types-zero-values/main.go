package main

import (
	"fmt"
	"strconv"
)

func main() {
	var count int // no value given: each starts at its zero value
	var price float64
	var name string
	var done bool
	fmt.Printf("count=%v price=%v name=%q done=%v\n", count, price, name, done)

	n := 7
	half := float64(n) / 2 // int to float64: written out, never automatic
	fmt.Println("half:", half)
	fmt.Println("back to int:", int(half)) // drops the fraction
	fmt.Println("as text:", strconv.Itoa(n)+" items")
}
