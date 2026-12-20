package main

import "fmt"

func main() {
	byLetter := map[string][]string{}
	for _, fruit := range []string{"apple", "kiwi", "apricot"} {
		first := fruit[:1] // the first letter
		byLetter[first] = append(byLetter[first], fruit)
	}
	fmt.Println(byLetter)
}
