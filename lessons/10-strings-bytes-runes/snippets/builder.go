package main

import (
	"fmt"
	"strings"
)

func main() {
	names := []string{"Ana", "José", "Zoë"}

	var b strings.Builder
	for i, n := range names {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(n) // adds a string
	}
	b.WriteRune('!') // adds one rune

	fmt.Println("builder:", b.String())
	fmt.Println("join:   ", strings.Join(names, ", "))
}
