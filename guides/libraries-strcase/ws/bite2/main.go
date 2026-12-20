package main

import (
	"fmt"

	"github.com/iancoleman/strcase"
)

func main() {
	fmt.Println("ToCamel drops letters it does not know:")
	for _, s := range []string{"café_au_lait", "naïve café", "über_cool", "日本語_name"} {
		fmt.Printf("  %-14q -> %q\n", s, strcase.ToCamel(s))
	}

	fmt.Println("The others copy them through, but only change the case of A to Z:")
	fmt.Printf("  ToSnake(%q) = %q\n", "ÜberFoo", strcase.ToSnake("ÜberFoo"))
	fmt.Printf("  ToScreamingSnake(%q) = %q\n", "café_au_lait", strcase.ToScreamingSnake("café_au_lait"))
}
