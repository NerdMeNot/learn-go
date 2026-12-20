package main

import (
	"fmt"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

func main() {
	fmt.Println("1. an attribute with nowhere to go")
	forgot := bluemonday.NewPolicy()
	forgot.AllowElements("p")
	forgot.AllowAttrs("class") // no OnElements or Globally, so this does nothing
	fmt.Println(forgot.Sanitize(`<p class="note">hi</p>`))

	placed := bluemonday.NewPolicy()
	placed.AllowElements("p")
	placed.AllowAttrs("class").OnElements("p")
	fmt.Println(placed.Sanitize(`<p class="note">hi</p>`))

	fmt.Println()
	fmt.Println("2. a pattern that is not anchored")
	attack := `<a href="javascript:alert('https')">x</a>`

	loose := bluemonday.NewPolicy()
	loose.AllowAttrs("href").Matching(regexp.MustCompile(`(?i)mailto|https?`)).OnElements("a")
	fmt.Println(loose.Sanitize(attack))

	anchored := bluemonday.NewPolicy()
	anchored.AllowAttrs("href").Matching(regexp.MustCompile(`(?i)^(mailto:|https?://)`)).OnElements("a")
	fmt.Println(anchored.Sanitize(attack))

	standard := bluemonday.NewPolicy()
	standard.AllowStandardURLs()
	standard.AllowAttrs("href").OnElements("a")
	fmt.Println(standard.Sanitize(attack))

	fmt.Println()
	fmt.Println("3. UGCPolicy's own id pattern")
	ugc := bluemonday.UGCPolicy()
	fmt.Println(ugc.Sanitize(`<p id="top">ok</p>`))
	fmt.Println(ugc.Sanitize(`<p id="top of the page! (1)">odd</p>`))
	fmt.Println(ugc.Sanitize(`<p id="!!!">dropped</p>`))
}
