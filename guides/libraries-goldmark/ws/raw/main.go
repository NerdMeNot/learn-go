package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
)

func render(md goldmark.Markdown, src string) string {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return err.Error()
	}
	return strings.TrimSpace(buf.String())
}

func main() {
	byDefault := goldmark.New()
	unsafe := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))

	for _, in := range []struct{ who, src string }{
		{"author", "<details><summary>Logs</summary>long output</details>"},
		{"commenter", `<img src=x onerror="alert(1)">`},
		{"commenter", "[free gift](javascript:alert(1))"},
	} {
		fmt.Printf("%s wrote:  %s\n", in.who, in.src)
		fmt.Printf("  default:     %s\n", render(byDefault, in.src))
		fmt.Printf("  WithUnsafe:  %s\n\n", render(unsafe, in.src))
	}
}
