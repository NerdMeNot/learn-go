package main

import "fmt"

func main() {
	var counts map[string]int // nil: reading works, writing does not
	fmt.Println(counts["go"], len(counts))
	counts["go"]++
	fmt.Println(counts)
}
