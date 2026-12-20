// A shop whose products are added by JavaScript. A plain HTTP client sees an empty list;
// Rod drives a real browser, so it sees what a visitor sees, and can type and click too.
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"example.com/rod/site"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func main() {
	srv := site.New()
	defer srv.Close()

	// What net/http gets back: the HTML, before any script has run.
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, line := range strings.Split(string(body), "\n") {
		if strings.Contains(line, `id="list"`) {
			fmt.Println("net/http sees:", line)
		}
	}

	// Find Chrome or Chromium on this machine, start it headless, connect to it.
	path, found := launcher.LookPath()
	if !found {
		panic("no Chrome or Chromium on this machine")
	}
	browser := rod.New().ControlURL(launcher.New().Bin(path).MustLaunch()).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(srv.URL)
	page.MustElement(".item") // waits until the first product exists
	for _, item := range page.MustElements(".item") {
		fmt.Printf("rod sees:       %s costs %s\n", item.MustElement(".name").MustText(), item.MustElement(".price").MustText())
	}

	page.MustElement("#q").MustInput("mug")
	page.MustElement("#go").MustClick()
	fmt.Println("after typing mug and clicking Search:", len(page.MustElements(".item")), "product left")
	fmt.Println("page title, asked with JavaScript:", page.MustEval("() => document.title").Str())
}
