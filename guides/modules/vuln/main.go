package main

import (
	"fmt"

	"golang.org/x/text/language"
)

func main() {
	// An Accept-Language header, as a web server would receive it.
	tags, _, err := language.ParseAcceptLanguage("fr-CH, fr;q=0.9, en;q=0.8")
	fmt.Println(tags, err)
}
