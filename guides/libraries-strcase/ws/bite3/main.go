package main

import (
	"fmt"
	"strings"

	"github.com/iancoleman/strcase"
)

// initialisms is the list Go's style guide asks to keep in capitals.
var initialisms = map[string]bool{"id": true, "http": true, "url": true, "xml": true, "api": true}

// goName turns any of the cases into a Go identifier. It lets strcase split
// the words (ToSnake handles acronyms well) and puts the capitals back itself.
func goName(s string) string {
	var b strings.Builder
	for _, w := range strings.Split(strcase.ToSnake(s), "_") {
		if initialisms[w] {
			b.WriteString(strings.ToUpper(w))
		} else if w != "" {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

func main() {
	fmt.Println("ToSnake keeps acronyms together. ToCamel flattens them:")
	for _, s := range []string{"HTTPServer", "XMLHttpRequest", "userID"} {
		fmt.Printf("  %-15s snake=%-18s camel=%s\n", s, strcase.ToSnake(s), strcase.ToCamel(s))
	}
	fmt.Println("  round trip:", strcase.ToCamel(strcase.ToSnake("HTTPServer")))

	fmt.Println("\nConfigureAcronym(\"ID\", \"ID\") only matches a whole string:")
	strcase.ConfigureAcronym("ID", "ID")
	fmt.Printf("  ToCamel(%q)      = %q\n", "ID", strcase.ToCamel("ID"))
	fmt.Printf("  ToCamel(%q)  = %q\n", "user_id", strcase.ToCamel("user_id"))
	fmt.Printf("  ToLowerCamel(%q) = %q\n", "ID", strcase.ToLowerCamel("ID"))

	fmt.Println("\nSplitting with ToSnake and doing the capitals ourselves:")
	for _, s := range []string{"user_id", "HTTPServer", "xml-http-request", "created_at"} {
		fmt.Printf("  %-18s -> %s\n", s, goName(s))
	}
}
