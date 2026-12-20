package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/mxschmitt/playwright-go"
)

const board = `<!doctype html>
<html>
<body>
<ul id="board">
  <li>09:14 Leeds</li>
  <li>09:31 York</li>
  <li>09:50 Hull</li>
</ul>
</body>
</html>`

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, board)
	}))
	defer srv.Close()

	pw, err := playwright.Run()
	if err != nil {
		log.Fatal(err)
	}
	defer pw.Stop()
	browser, err := pw.Chromium.Launch()
	if err != nil {
		log.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		log.Fatal(err)
	}
	if _, err := page.Goto(srv.URL); err != nil {
		log.Fatal(err)
	}

	rows := page.Locator("#board li")

	text, err := rows.TextContent()
	fmt.Printf("TextContent on 3 matches: %q, err: %v\n\n", text, err)

	text, err = rows.First().TextContent()
	fmt.Printf("First().TextContent():    %q, err: %v\n", text, err)

	texts, err := rows.AllTextContents()
	fmt.Printf("AllTextContents():        %q, err: %v\n", texts, err)
}
