package main

import "fmt"

func main() {
	var counts map[string]int
	fmt.Println("read:", counts["go"])
	counts["go"]++
	fmt.Println("wrote")
}
