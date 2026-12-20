package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gocolly/colly/v2"
)

func main() {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer site.Close()

	// The site is on 127.0.0.1 and a port that httptest picked.
	for _, glob := range []string{"127.0.0.1", "127.0.0.1:*"} {
		c := colly.NewCollector()
		err := c.Limit(&colly.LimitRule{DomainGlob: glob, Delay: 300 * time.Millisecond})
		if err != nil {
			fmt.Println("limit:", err)
			return
		}

		start := time.Now()
		for i := 1; i <= 4; i++ {
			c.Visit(fmt.Sprintf("%s/%d", site.URL, i))
		}
		// Four requests with 300ms after each would take 1.2 seconds.
		slowed := time.Since(start) >= 900*time.Millisecond
		fmt.Printf("DomainGlob %-14q four requests were slowed down: %v\n", glob, slowed)
	}
}
