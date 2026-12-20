// The first crawler: a goroutine for every link, and a WaitGroup to wait for them all.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"

	"example.com/crawl/fakeweb"
	"example.com/crawl/links"
	"example.com/crawl/stats"
)

var (
	web     *fakeweb.Web
	wg      sync.WaitGroup
	fetched atomic.Int64
)

func crawl(page string) {
	defer wg.Done()
	resp, err := http.Get(page)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	watch(fetched.Add(1))
	for _, l := range links.In(page, body) {
		if links.SameHost(l, page) {
			wg.Add(1)
			go crawl(l)
		}
	}
}

func main() {
	web = fakeweb.New()
	wg.Add(1)
	go crawl(web.Start())
	wg.Wait()
	fmt.Println("crawl finished")
}

// watch prints what the program holds each time the goroutine count passes a mark, and
// stops it at 10,000 goroutines: this crawl would never end on its own.
var next atomic.Int64

func watch(fetched int64) {
	marks := []int{100, 1000, 5000, 10000}
	i := next.Load()
	if int(i) >= len(marks) || stats.Goroutines() < marks[i] || !next.CompareAndSwap(i, i+1) {
		return
	}
	fmt.Printf("goroutines %6d  fetched %5d  different pages %4d  memory %4d MB  open files %5d\n",
		stats.Goroutines(), fetched, web.Distinct(), stats.MemMB(), stats.OpenFiles())
	if int(i) == len(marks)-1 {
		page, hits := web.MostHits()
		fmt.Printf("the site has %d pages; it has had %d requests, %d of them for %s\n",
			web.Pages("a"), web.Requests(), hits, page)
		fmt.Println("wg.Wait has not returned. Stopping here.")
		os.Exit(1)
	}
}
