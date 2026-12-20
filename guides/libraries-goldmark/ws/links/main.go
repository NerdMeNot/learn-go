package main

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark"
)

func main() {
	md := goldmark.New()
	for _, src := range []string{
		"[a](javascript:alert(1))",
		"[a](JaVaScRiPt:alert(1))",
		"[a](java&#9;script:alert(1))",
		"[a](java&#10;script:alert(1))",
		"[a](&#1;javascript:alert(1))",
		"[a](%6Aavascript:alert(1))",
		"<javascript:alert(1)>",
		"[a][r]\n\n[r]: javascript:alert(1)",
		"![a](javascript:alert(1))",
		"![a](data:image/svg+xml;base64,AAAA)",
		"![a](data:image/png;base64,AAAA)",
	} {
		var buf bytes.Buffer
		if err := md.Convert([]byte(src), &buf); err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("%q\n  -> %q\n", src, buf.String())
	}
}
