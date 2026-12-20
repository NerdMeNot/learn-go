package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/microcosm-cc/bluemonday"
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
	md := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))
	policy := bluemonday.UGCPolicy()

	src := "> Be kind.\n\nBy **Ana** <script>alert(1)</script>"

	fmt.Println("Markdown first, then bluemonday:")
	fmt.Println(policy.Sanitize(render(md, src)))

	fmt.Println()
	fmt.Println("bluemonday first, then Markdown:")
	fmt.Println(render(md, policy.Sanitize(src)))
}
