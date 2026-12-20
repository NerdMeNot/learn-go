package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
)

func main() {
	md := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe()))
	policy := bluemonday.UGCPolicy()
	policy.AllowElements("details", "summary")

	for _, src := range []string{
		"<details><summary>Logs</summary>long output</details>",
		`<img src=x onerror="alert(1)">`,
		"[free gift](javascript:alert(1))",
		"hello <script>alert(1)</script> **world**",
	} {
		var buf bytes.Buffer
		if err := md.Convert([]byte(src), &buf); err != nil {
			fmt.Println(err)
			continue
		}
		clean := policy.Sanitize(buf.String())
		fmt.Printf("%s\n  goldmark:   %s\n  bluemonday: %s\n\n", src, strings.TrimSpace(buf.String()), strings.TrimSpace(clean))
	}
}
