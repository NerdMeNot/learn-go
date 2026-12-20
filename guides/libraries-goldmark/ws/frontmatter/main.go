package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/yuin/goldmark"
)

const doc = "---\ntitle: Hello\ntags: [intro]\n---\n\n# Welcome\n"

func convert(src string) string {
	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(src), &buf); err != nil {
		log.Fatal(err)
	}
	return buf.String()
}

// split cuts a leading "---" block off the document.
func split(doc string) (meta, body string) {
	rest, ok := strings.CutPrefix(doc, "---\n")
	if !ok {
		return "", doc
	}
	meta, body, ok = strings.Cut(rest, "\n---\n")
	if !ok {
		return "", doc
	}
	return meta, body
}

func main() {
	fmt.Println("converted as it is:")
	fmt.Println(convert(doc))

	meta, body := split(doc)
	fmt.Printf("split first, front matter is %q, and the body gives:\n", meta)
	fmt.Println(convert(body))
}
