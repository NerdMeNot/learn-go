package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/gocolly/colly/v2"
)

var pages = map[string]string{
	"/": `<h1>Tiny Shop</h1>
<a href="/book/1">Slices for Beginners</a>
<a href="/book/2">Maps in a Month</a>
<a href="/book/3">Channels Without Tears</a>`,
	"/book/1": book("Slices for Beginners", "$12"),
	"/book/2": book("Maps in a Month", "$15"),
	"/book/3": book("Channels Without Tears", "$9"),
}

// book is a page as a browser would show it: the reviews list starts empty
// and a script fills it in.
func book(title, price string) string {
	return `<div class="book">
<h1>` + title + `</h1>
<p class="price">` + price + `</p>
<a href="/">Back to the shop</a>
<ul id="reviews"></ul>
<script>
document.getElementById("reviews").innerHTML = "<li>Loved it</li><li>Fast read</li>";
</script>
</div>`
}

func main() {
	shop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, page)
	}))
	defer shop.Close()

	c := colly.NewCollector()

	c.OnRequest(func(r *colly.Request) {
		fmt.Println("GET", r.URL.Path)
	})
	c.OnHTML("div.book", func(e *colly.HTMLElement) {
		reviews := e.DOM.Find("#reviews li").Length()
		fmt.Printf("  %s, %s, reviews found: %d\n", e.ChildText("h1"), e.ChildText(".price"), reviews)
	})
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		err := e.Request.Visit(e.Attr("href"))
		var seen *colly.AlreadyVisitedError
		if errors.As(err, &seen) {
			fmt.Println("  already visited", seen.Destination.Path)
		}
	})

	if err := c.Visit(shop.URL); err != nil {
		fmt.Println("error:", err)
	}
}
