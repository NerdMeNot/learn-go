package main

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	// What "view source" shows: a table with no tbody.
	const source = `<table id="prices"><tr><td>Go in Practice</td><td>$31.50</td></tr></table>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(source))
	if err != nil {
		panic(err)
	}

	fmt.Println("table > tr      :", doc.Find("table > tr").Length())
	fmt.Println("table > tbody > tr:", doc.Find("table > tbody > tr").Length())
	fmt.Println("table tr        :", doc.Find("table tr").Length())

	html, _ := goquery.OuterHtml(doc.Find("#prices"))
	fmt.Println(html)
}
