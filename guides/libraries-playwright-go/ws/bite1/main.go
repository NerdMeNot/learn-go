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

	all, _ := rows.All()
	fmt.Println("All() right after Goto:        ", len(all), "rows")

	n, _ := rows.Count()
	fmt.Println("Count() right after Goto:      ", n, "rows")

	rows.First().WaitFor()
	n, _ = rows.Count()
	fmt.Println("Count() after WaitFor:         ", n, "rows")

	// Load the page again, and this time ask with an assertion, which retries.
	if _, err := page.Reload(); err != nil {
		log.Fatal(err)
	}
	err = playwright.NewPlaywrightAssertions().Locator(rows).ToHaveCount(3)
	fmt.Println("ToHaveCount(3) after a reload: ", err)
}
