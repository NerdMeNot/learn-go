// Title casing: the old strings.Title, and cases.Title with and without NoLower.
package main

import (
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func main() {
	in := "the iPhone and McDonald's, USA"
	fmt.Println("input                   ", in)
	fmt.Println("strings.Title           ", strings.Title(in))
	fmt.Println("cases.Title             ", cases.Title(language.English).String(in))
	fmt.Println("cases.Title, NoLower    ", cases.Title(language.English, cases.NoLower).String(in))
}
