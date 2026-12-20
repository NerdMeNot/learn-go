package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

func convert(md goldmark.Markdown, src string) string {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		log.Fatal(err)
	}
	return buf.String()
}

func main() {
	gfm := goldmark.New(goldmark.WithExtensions(extension.GFM))
	withFootnotes := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote))

	for _, src := range []string{
		"Generics arrived.[^1]\n\n[^1]: Version 1.18.\n",
		"Generics arrived.[^1]\n\n[^1]: later\n",
	} {
		fmt.Printf("%q\n", src)
		fmt.Printf("  GFM:             %q\n", convert(gfm, src))
		fmt.Printf("  GFM + Footnote: %q\n\n", convert(withFootnotes, src))
	}
}
