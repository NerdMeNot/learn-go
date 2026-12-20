package main

import (
	"os"
	"regexp"
	"text/template"
)

// Patterns and templates written in the source: a mistake in them is a bug, so Must.
var (
	slugRE = regexp.MustCompile(`[^a-z0-9]+`)
	page   = template.Must(template.New("page").Parse("slug: {{.}}\n"))
)

func main() {
	slug := slugRE.ReplaceAllString("hello, go world", "-")
	page.Execute(os.Stdout, slug)
}
