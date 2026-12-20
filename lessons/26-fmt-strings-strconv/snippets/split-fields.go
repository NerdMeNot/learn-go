package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("%q\n", strings.Split("a,b,,c", ","))  // empty fields are kept
	fmt.Printf("%q\n", strings.Split("a,b,,", ","))   // trailing ones too
	fmt.Printf("%q\n", strings.Split("a.b", "."))     // the separator is plain text
	fmt.Printf("%q\n", strings.Split("a b  c", " "))  // two spaces: an empty field
	fmt.Printf("%q\n", strings.Fields(" a b  c\t\n")) // any run of white space

	fmt.Println(len(strings.Split("", ",")), "<- Split of an empty string")
	fmt.Println(len(strings.Fields("")), "<- Fields of an empty string")

	fmt.Printf("%q\n", strings.SplitN("k=v=w", "=", 2)) // at most two parts
	fmt.Printf("%q\n", strings.Split("héllo", ""))      // "" splits into UTF-8 characters
}
