package main

import "fmt"

func printAll(words []string, change func(string) string) {
	for _, w := range words {
		fmt.Println(change(w))
	}
}

func main() {
	words := []string{"pear", "fig"}
	printAll(words, func(w string) string {
		return w + "?"
	})
}
