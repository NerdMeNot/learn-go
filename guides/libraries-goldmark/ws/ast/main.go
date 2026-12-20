package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const source = `# Guide

Start with [setup](setup.md), then read [the API](https://example.com/api).

## Setup

Back to the [guide](index.md#top).
`

func main() {
	md := goldmark.New()
	src := []byte(source)
	doc := md.Parser().Parse(text.NewReader(src))

	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			line := n.Lines().At(0)
			fmt.Printf("heading %d: %s\n", n.Level, line.Value(src))
		case *ast.Link:
			dest := string(n.Destination)
			fmt.Printf("link: %s\n", dest)
			if !strings.Contains(dest, "://") {
				n.Destination = []byte(strings.Replace(dest, ".md", ".html", 1))
			}
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		log.Fatal(err)
	}

	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, src, doc); err != nil {
		log.Fatal(err)
	}
	fmt.Print("\n", buf.String())
}
