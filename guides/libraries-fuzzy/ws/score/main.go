package main

import (
	"fmt"

	"github.com/sahilm/fuzzy"
)

func main() {
	// The score of the same string as the pattern grows one letter at a time.
	word := "handler"
	for n := 1; n <= len(word); n++ {
		m := fuzzy.Find(word[:n], []string{"handler.go"})[0]
		fmt.Printf("%-9q score %d\n", word[:n], m.Score)
	}

	// Equal scores keep the order they came in.
	fmt.Println()
	for _, data := range [][]string{{"ax", "ay", "az"}, {"az", "ay", "ax"}} {
		var order []string
		for _, m := range fuzzy.Find("a", data) {
			order = append(order, m.Str)
		}
		fmt.Println("in:", data, "out:", order)
	}
}
