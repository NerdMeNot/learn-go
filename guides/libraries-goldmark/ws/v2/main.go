package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

const source = `## What's new?

- [x] Tables
- [ ] Footnotes

| Tool     | Does             |
|----------|------------------|
| goldmark | Markdown to HTML |

Press <kbd>Ctrl</kbd>+<kbd>C</kbd> to stop. Docs: https://pkg.go.dev/github.com/yuin/goldmark
`

func main() {
	p := parser.New(
		parser.WithAutoHeadingID(),
		parser.WithExtensions(extension.NewGFMParser()),
	)
	r := html.New(html.WithExtensions(extension.NewGFMHTMLRenderer()))

	src := []byte(source)
	doc := p.Parse(src)

	var buf bytes.Buffer
	if err := r.Render(&buf, src, doc); err != nil {
		log.Fatal(err)
	}
	fmt.Print(buf.String())
}
