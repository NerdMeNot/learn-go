package main

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/andybalholm/cascadia"
)

func main() {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(
		`<ul><li>one</li><li>two</li><li>three</li></ul>`))
	if err != nil {
		panic(err)
	}

	for _, sel := range []string{"li:first-child", "li:first", "li:eq(1)", "li["} {
		fmt.Printf("Find(%-16q) found %d\n", sel, doc.Find(sel).Length())
	}

	// Compile the selector yourself and the mistake becomes an error.
	for _, sel := range []string{"li:first-child", "li:first"} {
		m, err := cascadia.Compile(sel)
		if err != nil {
			fmt.Printf("Compile(%q): %v\n", sel, err)
			continue
		}
		fmt.Printf("Compile(%q) ok, FindMatcher found %d\n", sel, doc.FindMatcher(m).Length())
	}
}
