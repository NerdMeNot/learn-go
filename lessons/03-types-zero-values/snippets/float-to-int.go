package main

import "fmt"

func main() {
	huge := 1e20 // far beyond the largest int64
	fmt.Println("int64(1e20):", int64(huge))
	neg := -1e20
	fmt.Println("int64(-1e20):", int64(neg))
}
