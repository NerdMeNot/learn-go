package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
)

func convert(md goldmark.Markdown, src string) string {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		log.Fatal(err)
	}
	return buf.String()
}

func main() {
	auto := goldmark.New(goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	named := goldmark.New(goldmark.WithParserOptions(parser.WithAutoHeadingID(), parser.WithAttribute()))

	fmt.Print(convert(auto, "## Résumé\n\n## 日本語\n\n## 日本語\n"))
	fmt.Println()
	fmt.Print(convert(named, "## Résumé {#resume}\n\n## 日本語 {#nihongo}\n\n## 日本語 {#nihongo-2}\n"))
}
