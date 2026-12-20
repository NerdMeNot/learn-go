package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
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
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)

	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf); err != nil {
		log.Fatal(err)
	}
	fmt.Print(buf.String())
}
