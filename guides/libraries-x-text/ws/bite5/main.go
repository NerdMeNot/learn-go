// language.Make hides its errors, and a Matcher returns a tag that is not quite the one you listed.
package main

import (
	"fmt"

	"golang.org/x/text/language"
)

func main() {
	for _, s := range []string{"en_US", "english", "xx-not-valid"} {
		made := language.Make(s)
		_, err := language.Parse(s)
		fmt.Printf("%-14q Make gives %-6v Parse says: %v\n", s, made, err)
	}

	supported := []language.Tag{language.English, language.German, language.Japanese}
	matcher := language.NewMatcher(supported)
	tag, index, confidence := matcher.Match(language.Make("de-CH"))
	fmt.Println("\nde-CH matched:", tag, index, confidence)
	fmt.Println("tag == language.German:", tag == language.German)
	fmt.Println("supported[index]:", supported[index])
}
