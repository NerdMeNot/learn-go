package main

import (
	"fmt"
	"html"
	"html/template"
	"os"

	"github.com/microcosm-cc/bluemonday"
)

func main() {
	strict := bluemonday.StrictPolicy()
	page := template.Must(template.New("page").Parse("<h1>{{.}}</h1>\n"))

	typed := "<i>Tom & Jerry</i>"
	title := strict.Sanitize(typed)
	fmt.Printf("typed: %s\nclean: %s\n\n", typed, title)

	fmt.Println("clean string into the template:")
	page.Execute(os.Stdout, title)
	fmt.Println("unescaped first, then the template:")
	page.Execute(os.Stdout, html.UnescapeString(title))

	fmt.Println()
	fmt.Println("two paragraphs, tags stripped:")
	dense := "<p>Hello</p><p>World</p>"
	fmt.Printf("%q\n", strict.Sanitize(dense))
	spaced := bluemonday.StrictPolicy().AddSpaceWhenStrippingTag(true)
	fmt.Printf("%q\n", spaced.Sanitize(dense))
}
