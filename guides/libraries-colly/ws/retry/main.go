package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/gocolly/colly/v2"
)

func main() {
	hits := map[string]int{}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		if hits[r.URL.Path] == 1 {
			http.Error(w, "try again", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "<h1>finally</h1>")
	}))
	defer site.Close()

	fmt.Println("Visit again by hand:")
	c := colly.NewCollector()
	c.OnError(func(r *colly.Response, err error) {
		fmt.Println("  OnError:", r.StatusCode, err)
	})
	c.OnHTML("h1", func(e *colly.HTMLElement) {
		fmt.Println("  got:", e.Text)
	})
	for attempt := 1; attempt <= 3; attempt++ {
		err := c.Visit(site.URL + "/by-hand")
		fmt.Printf("  attempt %d returned: %v\n", attempt, err)
	}
	fmt.Println("  the server saw", hits["/by-hand"], "request")

	fmt.Println("Retry from OnError:")
	c = colly.NewCollector()
	retries := 0
	c.OnError(func(r *colly.Response, err error) {
		fmt.Println("  OnError:", r.StatusCode, err)
		if retries < 3 {
			retries++
			r.Request.Retry()
		}
	})
	c.OnHTML("h1", func(e *colly.HTMLElement) {
		fmt.Println("  got:", e.Text)
	})
	c.Visit(site.URL + "/retry")
	fmt.Println("  the server saw", hits["/retry"], "requests")
}
