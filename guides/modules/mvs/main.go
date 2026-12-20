package main

import (
	"fmt"

	"golang.org/x/net/idna"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func main() {
	title := cases.Title(language.English)
	fmt.Println(title.String("hello, gopher"))

	// A domain name with a non-ASCII letter, in the ASCII form DNS uses.
	ascii, err := idna.ToASCII("bücher.example")
	fmt.Println(ascii, err)
}
