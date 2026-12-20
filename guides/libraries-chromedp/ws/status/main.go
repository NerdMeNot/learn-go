package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/chromedp/chromedp"
)

func main() {
	log.SetFlags(0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "<h1>Nothing here</h1>")
	}))
	url := srv.URL + "/menu"

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	err := chromedp.Do(ctx, chromedp.Navigate(url))
	fmt.Println("Navigate to a 404:", err)
	text, err := chromedp.Run(ctx, chromedp.Text(chromedp.CSS("h1")))
	fmt.Printf("the page says %q, %v\n", text, err)

	resp, err := chromedp.Run(ctx, chromedp.NavigateResponse(url))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("NavigateResponse:", resp.Status, resp.StatusText)

	srv.Close() // now nothing is listening
	err = chromedp.Do(ctx, chromedp.Navigate(url))
	fmt.Println("Navigate to a closed port:", err)
}
