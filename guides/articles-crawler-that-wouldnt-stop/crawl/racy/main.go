// Fetch each page once: remember the pages already seen. Many goroutines share the map.
package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
)

var (
	wg   sync.WaitGroup
	seen = map[string]bool{}
)

func crawl(page string) {
	defer wg.Done()
	resp, err := http.Get(page)
	if err != nil {
		return
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, l := range links.In(page, body) {
		if links.SameHost(l, page) && !seen[l] {
			seen[l] = true
			wg.Add(1)
			go crawl(l)
		}
	}
}

func main() {
	web := fakeweb.New()
	defer web.Close()
	seen[web.Start()] = true
	wg.Add(1)
	go crawl(web.Start())
	wg.Wait()
	fmt.Println("pages fetched:", web.Requests())
}
