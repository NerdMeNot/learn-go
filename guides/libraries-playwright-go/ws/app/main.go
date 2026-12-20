package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/mxschmitt/playwright-go"
)

// The departures board is empty HTML. A script fills it in after 300 ms.
const board = `<!doctype html>
<html>
<head><title>Departures</title></head>
<body>
<h1>Departures</h1>
<ul id="board"></ul>
<script>
  setTimeout(() => {
    for (const row of ["09:14 Leeds", "09:31 York", "09:50 Hull"]) {
      const li = document.createElement("li");
      li.textContent = row;
      document.getElementById("board").append(li);
    }
  }, 300);
</script>
</body>
</html>`

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, board)
	}))
	defer srv.Close()

	// What http.Get sees: the HTML as the server sent it.
	resp, err := http.Get(srv.URL)
	if err != nil {
		log.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println("http.Get: rows in the HTML:", strings.Count(string(raw), "<li>"))

	// What a browser sees.
	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("could not start playwright: %v", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch()
	if err != nil {
		log.Fatalf("could not launch browser: %v", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		log.Fatalf("could not create page: %v", err)
	}
	if _, err := page.Goto(srv.URL); err != nil {
		log.Fatalf("could not goto: %v", err)
	}

	rows := page.Locator("#board li")
	if err := rows.First().WaitFor(); err != nil {
		log.Fatalf("no rows appeared: %v", err)
	}
	texts, err := rows.AllTextContents()
	if err != nil {
		log.Fatalf("could not read rows: %v", err)
	}
	title, _ := page.Title()
	fmt.Printf("playwright: %q has %d rows\n", title, len(texts))
	for _, t := range texts {
		fmt.Println("  ", t)
	}
}
