package main

import "fmt"

func main() {
	name := "José Álvarez"
	letters := []rune(name) // one element per rune
	fmt.Println("runes:", len(letters))
	fmt.Println(string(letters[:4]))
}
