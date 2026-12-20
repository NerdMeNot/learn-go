package main

import (
	"fmt"
	"strings"
)

func shout(word string) string {
	return word + "!"
}

func printAll(words []string, change func(string) string) {
	for _, w := range words {
		fmt.Println(change(w))
	}
}

func main() {
	words := []string{"pear", "fig"}
	printAll(words, shout)
	printAll(words, strings.ToUpper)
}
