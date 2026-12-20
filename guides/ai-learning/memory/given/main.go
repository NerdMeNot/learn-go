package main

import "fmt"

// Dedupe returns names without repeats, in the order they first appear.
func Dedupe(names []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func main() {
	names := []string{"mia", "li", "mia", "ana", "li"}
	fmt.Println(Dedupe(names))
	fmt.Println(names)
}
