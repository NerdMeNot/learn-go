package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/chromedp/chromedp"
)

const page = `<!doctype html>
<title>Lunch menu</title>
<h1>Today</h1>
<ul id="menu"></ul>
<script>
fetch("/menu.json").then(r => r.json()).then(items => {
  for (const item of items) {
    const li = document.createElement("li")
    li.textContent = item
    document.getElementById("menu").append(li)
  }
})
</script>`

func main() {
	log.SetFlags(0)
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page)
	})
	mux.HandleFunc("/menu.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `["Lentil soup", "Mushroom toast", "Lemon tart"]`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// What a plain GET sees: the page before its script has run.
	resp, err := http.Get(srv.URL)
	if err != nil {
		log.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("plain GET, list items in the HTML:", strings.Count(string(body), "<li"))

	// The same page in Chrome.
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	err = chromedp.Do(ctx,
		chromedp.Navigate(srv.URL),
		chromedp.WaitVisible(chromedp.CSS("#menu li")),
	)
	if err != nil {
		log.Fatal(err)
	}
	title, err := chromedp.Run(ctx, chromedp.Title())
	if err != nil {
		log.Fatal(err)
	}
	items, err := chromedp.Run(ctx, chromedp.Evaluate[[]string](
		`[...document.querySelectorAll("#menu li")].map(li => li.innerText)`))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("in Chrome, %q has %d items: %q\n", title, len(items), items)
}
