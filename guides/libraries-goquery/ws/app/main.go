package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/PuerkitoBio/goquery"
)

const page = `<!doctype html>
<html><body>
  <h1>Used Gophers</h1>
  <ul id="books">
    <li class="book"><a href="/books/1">Go in Practice</a> <span class="price">$31.50</span></li>
    <li class="book sold"><a href="/books/2">Concurrency in Go</a> <span class="price">$28.00</span></li>
    <li class="book"><a href="/books/3">Learning Go</a> <span class="price">$35.25</span></li>
  </ul>
</body></html>`

func main() {
	// A stand-in for a real website, so the program runs anywhere.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page)
	}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	books := doc.Find("li.book")
	fmt.Println("books:", books.Length())
	for i, li := range books.EachIter() {
		link := li.Find("a")
		href, _ := link.Attr("href")
		fmt.Printf("%d %-18s %-7s %s sold=%v\n", i, link.Text(), li.Find(".price").Text(), href, li.HasClass("sold"))
	}
	fmt.Println("still for sale:", doc.Find("li:not(.sold)").Length())

	// Nothing matched is not an error: you get an empty selection.
	nope := doc.Find(".nope")
	_, ok := nope.Attr("href")
	fmt.Printf("missing: length=%d text=%q attr ok=%v\n", nope.Length(), nope.Text(), ok)

	// Text() joins every text node under the list, whitespace and all.
	list := doc.Find("#books")
	fmt.Printf("Text():  %q\n", list.Text())
	fmt.Printf("tidied:  %q\n", goquery.Text(list, &goquery.TextOptions{Separator: " | ", Trim: true}))
}
