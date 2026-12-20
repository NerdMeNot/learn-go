// Command app title-cases its arguments with golang.org/x/text.
package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func main() {
	words := strings.Join(os.Args[1:], " ")
	if words == "" {
		words = "hello, tools"
	}
	fmt.Println(cases.Title(language.English).String(words))
}
