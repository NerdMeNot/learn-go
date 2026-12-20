package main

import "fmt"

func main() {
	seen := map[any]bool{}
	seen["go"] = true
	seen[42] = true
	fmt.Println("keys so far:", len(seen))

	seen[[]string{"a", "b"}] = true // compiles: a []string is an any
}
