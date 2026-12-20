package main

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// A common lazy-loading pattern: a placeholder for browsers with scripting,
// and the real image inside <noscript> for everyone else.
const page = `<div class="photo">
  <img class="lazy" src="placeholder.gif">
  <noscript><img src="/photos/cat.jpg"></noscript>
</div>`

func main() {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		panic(err)
	}
	fmt.Println("default:")
	fmt.Println("  noscript img:", doc.Find("noscript img").Length())
	fmt.Printf("  noscript text: %q\n", doc.Find("noscript").Text())

	doc, err = goquery.NewDocumentFromReaderWithOptions(strings.NewReader(page),
		html.ParseOptionEnableScripting(false))
	if err != nil {
		panic(err)
	}
	src, _ := doc.Find("noscript img").Attr("src")
	fmt.Println("scripting off:")
	fmt.Println("  noscript img:", doc.Find("noscript img").Length())
	fmt.Println("  src:", src)
}
