package main

import (
	"fmt"

	"github.com/microcosm-cc/bluemonday"
)

func main() {
	policy := bluemonday.UGCPolicy()

	for _, in := range []string{
		`<h2 id="nav" class="banner">Hi</h2>`,
		`<img src="https://tracker.example/pixel.gif" width="1" height="1">`,
		`<a href="//other.example/page">scheme-relative link</a>`,
		`<a href="https://example.com/" target="_blank">new tab</a>`,
		`<p data-user="42" style="position:fixed">styled</p>`,
		`<iframe src="https://example.com/"></iframe><form action="/buy"><input name="card"></form>`,
		`<table><tr><td>cell</td></tr></table>`,
	} {
		fmt.Println("in:  ", in)
		fmt.Println("out: ", policy.Sanitize(in))
		fmt.Println()
	}
}
