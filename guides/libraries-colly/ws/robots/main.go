package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/gocolly/colly/v2"
)

func main() {
	var seen []string
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path)
		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "User-agent: *\nDisallow: /private/\n")
			return
		}
		fmt.Fprint(w, "<h1>hello</h1>")
	}))
	defer site.Close()

	c := colly.NewCollector()
	fmt.Println("IgnoreRobotsTxt:", c.IgnoreRobotsTxt)

	for _, path := range []string{"/menu", "/private/staff"} {
		err := c.Visit(site.URL + path)
		fmt.Printf("%-15s %v\n", path, err)
	}
	fmt.Println("the server saw:", seen)
}
