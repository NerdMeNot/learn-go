package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/chromedp/chromedp"
)

const page = `<!doctype html>
<p>Lemon tart: <span id="price">Loading...</span></p>
<script>
setTimeout(() => {
  const price = document.getElementById("price")
  price.textContent = "4.50"
  price.className = "ready"
}, 400)
</script>`

func main() {
	log.SetFlags(0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page)
	}))
	defer srv.Close()

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL)); err != nil {
		log.Fatal(err)
	}
	early, err := chromedp.Run(ctx, chromedp.Text(chromedp.CSS("#price")))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("right after Navigate: %q\n", early)

	err = chromedp.Do(ctx, chromedp.WaitVisible(chromedp.CSS("#price.ready")))
	if err != nil {
		log.Fatal(err)
	}
	late, err := chromedp.Run(ctx, chromedp.Text(chromedp.CSS("#price")))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("after waiting for .ready: %q\n", late)
}
